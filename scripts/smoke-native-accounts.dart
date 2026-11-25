// Uses the native adapter against a real test API and private development email.
// Invoked by smoke-registration.py with WOLLY_SMOKE_NATIVE=1.
import 'dart:io';

import '../apps/reader/lib/core/api/account_api.dart';

void check(bool condition, String message) {
  if (!condition) throw StateError(message);
}

Future<void> main() async {
  final env = Platform.environment;
  final api = AccountApi(env['WOLLY_API_ORIGIN']!);
  final outbox = env['WOLLY_SMOKE_EMAIL_OUTBOX']!;
  final dsn = env['WOLLY_TEST_DATABASE_URL']!;
  Future<String> delivered(EmailChallenge c) async {
    final mail = File('$outbox/reader-creator/${c.id}.eml');
    for (var i = 0; i < 100; i++) {
      if (await mail.exists()) {
        final code = RegExp(r'\b[0-9]{6}\b')
            .firstMatch(await mail.readAsString());
        if (code != null) return code.group(0)!;
      }
      await Future<void>.delayed(const Duration(milliseconds: 100));
    }
    throw StateError('Native OTP delivery timed out');
  }

  Future<void> allowNext(EmailChallenge c) async {
    // IDs come from the API's random hex generator; never interpolate user input.
    check(RegExp(r'^[a-f0-9]+$').hasMatch(c.id), 'Unexpected challenge ID');
    final result = await Process.run('psql', [
      dsn,
      '-v',
      'ON_ERROR_STOP=1',
      '-c',
      "UPDATE accounts.challenges SET created_at=now()-interval '2 minutes' WHERE id='${c.id}'",
    ]);
    check(result.exitCode == 0, 'Test clock adjustment failed');
  }

  Future<void> denied() async {
    try {
      await api.session();
      throw StateError('Logged-out native session accepted');
    } on AccountException catch (e) {
      check(e.code == 'unauthenticated', 'Unexpected session denial');
    }
  }

  final email = 'native-${DateTime.now().microsecondsSinceEpoch}@example.com';
  final signup = await api.register({
    'firstName': 'Ama',
    'lastName': 'Mensah',
    'dateOfBirth': '1995-04-12',
    'email': email,
    'phoneCountry': 'GH',
    'phoneNumber': '+233241234567',
  });
  final created = await api.verify(signup.id, await delivered(signup));
  check(
    created.email == email && created.emailVerified && !created.creatorEnabled,
    'Invalid native registration',
  );
  check(
    (await api.session()).accountId == created.accountId,
    'Native bearer session rejected',
  );
  await api.logout();
  check(api.currentAccount == null, 'Native account cache not cleared');
  await denied();
  await allowNext(signup);
  final login = await api.signIn(email);
  final code = await delivered(login);
  try {
    await api.verify(login.id, code == '000000' ? '111111' : '000000');
    throw StateError('Wrong native OTP accepted');
  } on AccountException catch (e) {
    check(e.code == 'invalid_otp', 'Incorrect OTP recovery code');
  }
  await allowNext(login);
  final replacement = await api.resend(login.id);
  try {
    await api.verify(login.id, code);
    throw StateError('Superseded OTP accepted');
  } on AccountException catch (e) {
    check(e.code == 'invalid_otp', 'Unexpected superseded OTP response');
  }
  final signedIn = await api.verify(
    replacement.id,
    await delivered(replacement),
  );
  check(
    signedIn.accountId == created.accountId &&
        signedIn.readerProfileId == created.readerProfileId,
    'Sign-in changed native identity',
  );
  await api.logout();
  await denied();
  stdout.writeln(
    'Native Go API integration passed: registration, email delivery, OTP verification, bearer session, sign-out, sign-in, retry, resend and session revocation.',
  );
}
