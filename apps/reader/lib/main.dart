import 'package:flutter/material.dart';
import 'core/api/account_api.dart';
import 'features/accounts/account_screen.dart';

void main() => runApp(const WollyReader());

class WollyReader extends StatefulWidget {
  const WollyReader({super.key});
  @override
  State<WollyReader> createState() => _WollyReaderState();
}

class _WollyReaderState extends State<WollyReader> {
  // One native session for this app instance, shared by account/reader screens.
  final accounts = AccountApi(const String.fromEnvironment('WOLLY_API_ORIGIN',
      defaultValue: 'http://127.0.0.1:8080'));

  @override
  Widget build(BuildContext context) => MaterialApp(
        title: 'Wolly reader',
        theme: ThemeData(colorSchemeSeed: const Color(0xff224e43)),
        home: AccountScreen(api: accounts),
      );
}
