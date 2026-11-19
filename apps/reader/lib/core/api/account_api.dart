import 'dart:convert';
import 'dart:io';

class AccountException implements Exception {
  final String code, message;
  AccountException(this.code, this.message);
  @override
  String toString() => message;
}

class WollyAccount {
  final String firstName, email, accountId, readerProfileId;
  final bool emailVerified, creatorEnabled;
  WollyAccount.fromJson(Map<String, dynamic> data)
      : firstName = data['firstName'] as String,
        email = data['email'] as String,
        accountId = data['accountId'] as String,
        readerProfileId = data['readerProfileId'] as String,
        emailVerified = data['emailVerified'] as bool,
        creatorEnabled = data['creatorEnabled'] as bool;
}

class EmailChallenge {
  final String id;
  final int expiresInSeconds;
  EmailChallenge.fromJson(Map<String, dynamic> data)
      : id = data['challengeId'] as String,
        expiresInSeconds = data['expiresInSeconds'] as int {
    if (id.isEmpty || expiresInSeconds <= 0) {
      throw const FormatException('Invalid email challenge');
    }
  }
}

/// Native session is memory-only. Never persist bearer tokens in preferences.
class AccountApi {
  final Uri origin;
  String? _token;
  WollyAccount? _account;
  WollyAccount? get currentAccount => _account;
  AccountApi(String origin) : origin = Uri.parse(origin);
  Future<Map<String, dynamic>> request(String path,
      [Map<String, dynamic>? body]) async {
    final client = HttpClient()..connectionTimeout = const Duration(seconds: 5);
    try {
      final request = await client
          .openUrl(
              body == null ? 'GET' : 'POST', origin.resolve('/api/v1/$path'))
          .timeout(const Duration(seconds: 5));
      request.headers.set(HttpHeaders.acceptHeader, 'application/json');
      if (_token != null) {
        request.headers.set(HttpHeaders.authorizationHeader, 'Bearer $_token');
      }
      if (body != null) {
        request.headers.contentType = ContentType.json;
        request.write(jsonEncode(body));
      }
      final response =
          await request.close().timeout(const Duration(seconds: 10));
      final raw = await utf8.decoder
          .bind(response)
          .join()
          .timeout(const Duration(seconds: 10));
      final decoded = jsonDecode(raw) as Map<String, dynamic>;
      if (response.statusCode >= 400) {
        final error = decoded['error'] as Map?;
        throw AccountException(
            error?['code'] as String? ?? 'service_unavailable',
            error?['message'] as String? ?? 'Account service unavailable');
      }
      return decoded['data'] as Map<String, dynamic>;
    } finally {
      client.close(force: true);
    }
  }

  Future<EmailChallenge> register(Map<String, dynamic> profile) async =>
      EmailChallenge.fromJson(await request('auth/registrations', profile));

  Future<EmailChallenge> signIn(String email) async => EmailChallenge.fromJson(
      await request('auth/email-challenges', {'email': email}));

  Future<EmailChallenge> resend(String challengeId) async =>
      EmailChallenge.fromJson(
          await request('auth/email-resends', {'challengeId': challengeId}));

  Future<WollyAccount> session() async {
    try {
      final account = WollyAccount.fromJson(await request('auth/session'));
      _account = account;
      return account;
    } on AccountException catch (e) {
      if (e.code == 'unauthenticated') {
        _token = null;
        _account = null;
      }
      rethrow;
    }
  }

  Future<WollyAccount> verify(String challengeId, String code) async {
    final data = await request('auth/email-verifications',
        {'challengeId': challengeId, 'code': code, 'client': 'mobile'});
    final token = data['sessionToken'];
    if (token is! String || token.isEmpty) {
      throw const FormatException('Missing mobile session');
    }
    final account =
        WollyAccount.fromJson(data['account'] as Map<String, dynamic>);
    _token = token;
    _account = account;
    return account;
  }

  Future<void> logout() async {
    await request('auth/logout', {});
    _token = null;
    _account = null;
  }
}
