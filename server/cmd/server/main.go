package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"findnodus/server/internal/config"
	"findnodus/server/internal/devices"
	"findnodus/server/internal/tracker"
	"findnodus/server/internal/updates"
	"findnodus/server/internal/web"
)

func main() {
	cfg := config.Load()

	store, err := devices.NewStore(cfg.DataPath)
	if err != nil {
		log.Fatalf("init store: %v", err)
	}
	hub := tracker.NewHub(store)
	upd := updates.NewManager("data/updates")
	ui := web.NewHandlers(store, hub, cfg.AdminUser, cfg.AdminPass)

	mux := http.NewServeMux()
	mux.HandleFunc("/", ui.RedirectToFind)
	mux.HandleFunc("/find", ui.FindUI)
	mux.HandleFunc("/admin", ui.RequireAdmin(ui.AdminUI))
	mux.HandleFunc("/ws", hub.ServeWS)
	mux.HandleFunc("/health", ui.Health)
	mux.HandleFunc("/api/version", upd.HandleVersion)
	mux.HandleFunc("/updates/FindNodus.apk", upd.HandleDownloadAPK)
	mux.HandleFunc("/api/admin/upload-apk", ui.RequireAdmin(upd.HandleUploadAPK))
	mux.HandleFunc("/api/admin/redirect-server", ui.RequireAdmin(upd.HandleSetRedirect))
	mux.HandleFunc("/api/admin/devices", ui.RequireAdmin(ui.ListDevices))
	mux.HandleFunc("/api/find", ui.FindLocation)
	mux.HandleFunc("/api/find/ring", ui.RingDevice)
	mux.HandleFunc("/api/find/flash", ui.FlashDevice)
	mux.HandleFunc("/api/find/lost", ui.LostModeDevice)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	port := strings.TrimPrefix(cfg.Addr, ":")
	if idx := strings.LastIndex(cfg.Addr, ":"); idx >= 0 {
		port = cfg.Addr[idx+1:]
	}

	fmt.Println("====================================================")
	fmt.Println("  FindNodus Server — Поиск устройств (порт " + port + ")")
	fmt.Println("====================================================")
	fmt.Printf("  Поиск (для всех):  http://127.0.0.1:%s/find\n", port)
	fmt.Printf("  Админ-панель:      http://127.0.0.1:%s/admin  (логин: %s)\n", port, cfg.AdminUser)
	for _, ip := range localIPv4s() {
		fmt.Printf("  В сети (/find):    http://%s:%s/find\n", ip, port)
		fmt.Printf("  Для телефона (WS): ws://%s:%s/ws\n", ip, port)
	}
	fmt.Println("====================================================")

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func localIPv4s() []string {
	var ips []string
	ifaces, err := net.Interfaces()
	if err != nil {
		return ips
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok || ipNet.IP == nil {
				continue
			}
			v4 := ipNet.IP.To4()
			if v4 == nil || v4.IsLoopback() || v4.IsLinkLocalUnicast() {
				continue
			}
			ips = append(ips, v4.String())
		}
	}
	return ips
}
