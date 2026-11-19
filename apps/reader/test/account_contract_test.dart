import 'package:flutter_test/flutter_test.dart';
import 'package:wolly_reader/core/api/account_api.dart';

void main() {
  test(
      'verified account wire fields preserve reader identity and creator default',
      () {
    final account = WollyAccount.fromJson({
      'firstName': 'Ama',
      'email': 'ama@example.com',
      'accountId': 'account-1',
      'readerProfileId': 'reader-1',
      'emailVerified': true,
      'creatorEnabled': false
    });
    expect(account.emailVerified, true);
    expect(account.creatorEnabled, false);
    expect(account.readerProfileId, 'reader-1');
    expect(() => WollyAccount.fromJson({'firstName': 'Ama'}),
        throwsA(isA<TypeError>()));
  });
}
