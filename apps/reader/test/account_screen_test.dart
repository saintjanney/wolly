import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:wolly_reader/core/api/account_api.dart';
import 'package:wolly_reader/features/accounts/account_screen.dart';
import 'package:wolly_reader/main.dart';

class FixtureAccounts extends AccountApi {
  FixtureAccounts() : super('http://unused.invalid');
  Map<String, dynamic>? profile;
  String? address;
  bool failLogout = false;
  WollyAccount? stored;
  final challenge = EmailChallenge.fromJson(
      {'challengeId': 'own-challenge', 'expiresInSeconds': 600});
  @override
  WollyAccount? get currentAccount => stored;
  @override
  Future<EmailChallenge> register(Map<String, dynamic> profile) async {
    this.profile = profile;
    return challenge;
  }

  @override
  Future<EmailChallenge> signIn(String email) async {
    address = email;
    return challenge;
  }

  @override
  Future<WollyAccount> verify(String id, String code) async {
    expect(id, challenge.id);
    if (code != '123456') {
      throw AccountException('invalid_otp', 'Incorrect code. Try again.');
    }
    return stored = WollyAccount.fromJson({
      'firstName': 'Ama',
      'email': 'ama@example.com',
      'accountId': 'account-1',
      'readerProfileId': 'reader-1',
      'emailVerified': true,
      'creatorEnabled': false
    });
  }

  @override
  Future<void> logout() async {
    if (failLogout) {
      throw AccountException('service_unavailable', 'Please retry sign out.');
    }
    stored = null;
  }
}

void main() {
  testWidgets('mobile opens account creation without a diagnostics request',
      (tester) async {
    await tester.pumpWidget(const WollyReader());
    expect(find.text('Create your account'), findsOneWidget);
    expect(find.text('API connected'), findsNothing);
  });
  testWidgets(
      'account form submits registration, retries OTP, signs out and signs in',
      (tester) async {
    final api = FixtureAccounts();
    await tester.pumpWidget(MaterialApp(home: AccountScreen(api: api)));
    Future<void> fill(String label, String value) async {
      final field = find.widgetWithText(TextFormField, label);
      await tester.ensureVisible(field);
      await tester.enterText(field, value);
    }

    Future<void> tap(String text) async {
      FocusManager.instance.primaryFocus?.unfocus();
      await tester.pumpAndSettle();
      final button = find.text(text);
      await tester.ensureVisible(button);
      await tester.pumpAndSettle();
      await tester.tap(button);
      await tester.pumpAndSettle();
    }

    await fill('First name', 'Ama');
    await fill('Last name', 'Mensah');
    await fill('Date of birth', '1995-04-12');
    await fill('Email', 'ama@example.com');
    await fill('Phone country (optional)', 'GH');
    await fill('Phone number (optional)', '+233241234567');
    await tap('Send email code');
    expect(api.profile?['email'], 'ama@example.com');
    expect(api.profile?['dateOfBirth'], '1995-04-12');
    expect(api.profile?['phoneCountry'], 'GH');
    expect(api.profile?['phoneNumber'], '+233241234567');
    await fill('Verification code', '000000');
    await tap('Verify and continue');
    expect(find.text('Incorrect code. Try again.'), findsOneWidget);
    await fill('Verification code', '123456');
    await tap('Verify and continue');
    expect(find.text('Welcome, Ama'), findsOneWidget);
    api.failLogout = true;
    await tap('Sign out');
    expect(find.text('Welcome, Ama'), findsOneWidget);
    expect(find.text('Please retry sign out.'), findsOneWidget);
    api.failLogout = false;
    await tap('Sign out');
    expect(api.currentAccount, isNull);
    expect(find.text('Sign in with email'), findsOneWidget);
    await tap('Send email code');
    expect(api.address, 'ama@example.com');
    await fill('Verification code', '123456');
    await tap('Verify and continue');
    expect(find.text('Welcome, Ama'), findsOneWidget);
    // A newly mounted account surface uses the same app-owned session.
    await tester.pumpWidget(MaterialApp(
        home: AccountScreen(key: const ValueKey('reopened'), api: api)));
    expect(find.text('Welcome, Ama'), findsOneWidget);
  });
}
