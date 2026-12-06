// Mirrors the Figma variable collection "Salvia Tokens" (Dark mode).
import 'package:material_ui/material_ui.dart';

abstract final class SalviaTokens {
  // Background and surface
  static const bgTop = Color(0xFF1A1352);
  static const bgBottom = Color(0xFF070517);
  static const bgBase = Color(0xFF100D1E);
  static const card = Color(0xFF191731);
  static const glass = Color(0x12FFFFFF);
  static const glassBorder = Color(0x1FFFFFFF);
  // Brand
  static const violet = Color(0xFF8453CE);
  static const lilac = Color(0xFF9D7BEA);
  static const blue = Color(0xFF4FA8FF);
  static const cyan = Color(0xFF7FE5FF);
  static const pink = Color(0xFFF078F0);
  // State
  static const connected = Color(0xFF10D9A0);
  static const busy = Color(0xFFFFB547);
  static const error = Color(0xFFFF5C7A);
  // Text
  static const textPrimary = Color(0xFFFFFFFF);
  static const textMuted = Color(0xFFA9A1D8);
  // Mobile navigation and settings accents.
  static const navBackground = Color(0xE0070517);
  static const navActive = Color(0x598453CE);
  static const navActiveIcon = Color(0xFFC9B6FF);
  static const settingsIcon = Color(0xFFB9A4F5);
  static const orbDisc = Color(0xEB0C0922);
  // Radius and spacing
  static const radiusSm = 12.0, radiusMd = 16.0, radiusLg = 24.0;
  static const spaceXs = 4.0, spaceSm = 8.0, spaceMd = 16.0, spaceLg = 24.0;
  // Overlay on top of the starfield background (alpha 12% -> 40%)
  static const bgOverlay = LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [Color(0x1F1A1352), Color(0x66070517)],
  );
}
