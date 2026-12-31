import 'package:flutter/material.dart';

/// Soft lavender-rose palette — calm, cozy, and gentle on the eyes.
class PastelPalette {
  PastelPalette._();

  static const Color bg = Color(0xFF14121B);
  static const Color bgElevated = Color(0xFF1A1724);
  static const Color surface = Color(0xFF1E1B29);
  static const Color surfaceSoft = Color(0xFF272236);
  static const Color border = Color(0xFF332D45);

  static const Color lavender = Color(0xFFB794F4);
  static const Color lavenderSoft = Color(0xFF9F7AEA);
  static const Color rose = Color(0xFFF4A5C4);
  static const Color roseSoft = Color(0xFFE88BB0);
  static const Color mint = Color(0xFF8CE0BE);
  static const Color coral = Color(0xFFF2969E);

  static const Color textPrimary = Color(0xFFF4F1FA);
  static const Color textSecondary = Color(0xFFA9A2BE);
  static const Color textMuted = Color(0xFF7B7394);

  static const LinearGradient primaryGradient = LinearGradient(
    colors: [lavender, rose],
    begin: Alignment.topLeft,
    end: Alignment.bottomRight,
  );

  static const LinearGradient subtleCardGradient = LinearGradient(
    colors: [Color(0xFF211D2D), Color(0xFF1C1826)],
    begin: Alignment.topLeft,
    end: Alignment.bottomRight,
  );
}

ThemeData buildPastelTheme() {
  final scheme = ColorScheme.dark(
    brightness: Brightness.dark,
    primary: PastelPalette.lavender,
    onPrimary: const Color(0xFF181422),
    secondary: PastelPalette.rose,
    onSecondary: const Color(0xFF1E1420),
    surface: PastelPalette.surface,
    onSurface: PastelPalette.textPrimary,
    error: PastelPalette.coral,
    onError: const Color(0xFF201216),
  );

  return ThemeData(
    useMaterial3: true,
    brightness: Brightness.dark,
    colorScheme: scheme,
    scaffoldBackgroundColor: PastelPalette.bg,
    fontFamily: 'Roboto',
    appBarTheme: const AppBarTheme(
      backgroundColor: Colors.transparent,
      elevation: 0,
      centerTitle: false,
      foregroundColor: PastelPalette.textPrimary,
    ),
    snackBarTheme: SnackBarThemeData(
      backgroundColor: PastelPalette.surfaceSoft,
      contentTextStyle: const TextStyle(
        color: PastelPalette.textPrimary,
        fontSize: 13.5,
      ),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(14),
        side: const BorderSide(color: PastelPalette.border),
      ),
      behavior: SnackBarBehavior.floating,
    ),
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: PastelPalette.bgElevated,
      contentPadding: const EdgeInsets.symmetric(horizontal: 18, vertical: 16),
      hintStyle: const TextStyle(color: PastelPalette.textMuted),
      border: OutlineInputBorder(
        borderRadius: BorderRadius.circular(16),
        borderSide: const BorderSide(color: PastelPalette.border),
      ),
      enabledBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(16),
        borderSide: const BorderSide(color: PastelPalette.border),
      ),
      focusedBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(16),
        borderSide: const BorderSide(color: PastelPalette.lavender, width: 1.5),
      ),
    ),
  );
}
