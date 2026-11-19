import 'dart:convert';
import 'dart:io';
import 'package:flutter_test/flutter_test.dart';
import 'package:wolly_reader/core/api/account_api.dart';

void main() {
  test(
      'native account transport integrates signup, sign-in, verification, session and logout',
      () async {
    final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    addTearDown(() => server.close(force: true));
    final api = AccountApi('http://127.0.0.1:${server.port}');
    final account = {
      'firstName': 'Ama',
      'email': 'ama@example.com',
      'accountId': 'account-1',
      'readerProfileId': 'reader-1',
      'emailVerified': true,
      'creatorEnabled': false
    };
    final paths = <String>[];
    bool revoked = false;
    final subscription = server.listen((request) async {
      final raw = await utf8.decoder.bind(request).join();
      final body = raw.isEmpty
          ? <String, dynamic>{}
          : jsonDecode(raw) as Map<String, dynamic>;
      final path = request.uri.path.split('/').last;
      paths.add(path);
      request.response.headers.contentType = ContentType.json;
      Object data;
      if (['registrations', 'email-challenges', 'email-resends']
          .contains(path)) {
        expect(request.method, 'POST');
        if (path == 'email-resends') {
          expect(body, {'challengeId': 'own-challenge'});
        } else {
          expect(body['email'], 'ama@example.com');
        }
        data = {
          'data': {'challengeId': 'own-challenge', 'expiresInSeconds': 600}
        };
      } else if (path == 'email-verifications') {
        expect(body['client'], 'mobile');
        expect(body['challengeId'], 'own-challenge');
        if (body['code'] != '123456') {
          request.response.statusCode = 422;
          data = {
            'error': {
              'code': body['code'] == '000000' ? 'invalid_otp' : 'otp_expired',
              'message': 'Request another code'
            }
          };
        } else {
          data = {
            'data': {
              'sessionToken': 'private-session',
              'expiresInSeconds': 28800,
              'account': account
            }
          };
        }
      } else if (path == 'logout') {
        expect(request.headers.value(HttpHeaders.authorizationHeader),
            'Bearer private-session');
        revoked = true;
        data = {
          'data': {'signedOut': true}
        };
      } else {
        expect(path, 'session');
        if (revoked) {
          expect(
              request.headers.value(HttpHeaders.authorizationHeader), isNull);
          request.response.statusCode = 401;
          data = {
            'error': {'code': 'unauthenticated', 'message': 'Sign in'}
          };
        } else {
          expect(request.headers.value(HttpHeaders.authorizationHeader),
              'Bearer private-session');
          data = {'data': account};
        }
      }
      request.response.write(jsonEncode(data));
      await request.response.close();
    });
    addTearDown(subscription.cancel);
    final registration = await api.register({
      'firstName': 'Ama',
      'lastName': 'Mensah',
      'dateOfBirth': '1995-04-12',
      'email': 'ama@example.com'
    });
    expect(registration.expiresInSeconds, 600);
    await expectLater(
        api.verify(registration.id, '000000'),
        throwsA(isA<AccountException>()
            .having((e) => e.code, 'code', 'invalid_otp')));
    await expectLater(
        api.verify(registration.id, '999999'),
        throwsA(isA<AccountException>()
            .having((e) => e.code, 'code', 'otp_expired')));
    final renewed = await api.resend(registration.id);
    expect((await api.verify(renewed.id, '123456')).email, 'ama@example.com');
    expect(api.currentAccount, isNotNull);
    expect((await api.session()).readerProfileId, 'reader-1');
    await api.logout();
    expect(api.currentAccount, isNull);
    await expectLater(
        api.session(),
        throwsA(isA<AccountException>()
            .having((e) => e.code, 'code', 'unauthenticated')));
    revoked = false;
    final login = await api.signIn('ama@example.com');
    expect((await api.verify(login.id, '123456')).accountId, 'account-1');
    expect(
        paths,
        containsAll([
          'registrations',
          'email-challenges',
          'email-resends',
          'email-verifications',
          'session',
          'logout'
        ]));
  });
}
