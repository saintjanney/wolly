import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import '../../core/api/account_api.dart';

class AccountScreen extends StatefulWidget {
  final AccountApi api;
  const AccountScreen({super.key, required this.api});
  @override
  State<AccountScreen> createState() => _AccountScreenState();
}

class _AccountScreenState extends State<AccountScreen> {
  AccountApi get api => widget.api;
  final form = GlobalKey<FormState>();
  final first = TextEditingController(),
      last = TextEditingController(),
      dob = TextEditingController(),
      email = TextEditingController(),
      phone = TextEditingController(),
      country = TextEditingController(),
      code = TextEditingController();
  bool login = false, busy = false;
  String? challenge, error;
  WollyAccount? account;
  int cooldown = 0, remaining = 0;
  DateTime? expiresAt, resendAt;
  bool blocked = false;
  Timer? timer;
  @override
  void initState() {
    super.initState();
    account = api.currentAccount;
  }

  @override
  void dispose() {
    timer?.cancel();
    for (final c in [first, last, dob, email, phone, country, code]) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> run(Future<void> Function() action) async {
    setState(() {
      busy = true;
      error = null;
    });
    try {
      await action();
    } catch (e) {
      if (mounted) {
        setState(() {
          error = e.toString();
          if (e is AccountException &&
              ['otp_expired', 'otp_attempts_exceeded'].contains(e.code)) {
            blocked = true;
            if (e.code == 'otp_expired') {
              remaining = 0;
              expiresAt = DateTime.now();
            }
          }
        });
      }
    } finally {
      if (mounted) {
        setState(() => busy = false);
      }
    }
  }

  void acceptChallenge(EmailChallenge value) {
    challenge = value.id;
    remaining = value.expiresInSeconds;
    expiresAt = DateTime.now().add(Duration(seconds: remaining));
    resendAt = DateTime.now().add(const Duration(seconds: 60));
    cooldown = 60;
    blocked = false;
    code.clear();
    timer?.cancel();
    timer = Timer.periodic(const Duration(seconds: 1), (t) {
      if (!mounted) {
        t.cancel();
        return;
      }
      setState(() {
        final now = DateTime.now();
        cooldown = (resendAt!.difference(now).inMilliseconds / 1000)
            .ceil()
            .clamp(0, 60);
        remaining = (expiresAt!.difference(now).inMilliseconds / 1000)
            .ceil()
            .clamp(0, 600);
      });
    });
  }

  Widget field(String title, TextEditingController controller,
          {bool required = true,
          TextInputType? keyboard,
          int? maxLength,
          String? hint,
          String? Function(String?)? validate,
          Iterable<String>? autofillHints,
          List<TextInputFormatter>? inputFormatters}) =>
      Padding(
          padding: const EdgeInsets.symmetric(vertical: 8),
          child: TextFormField(
              controller: controller,
              decoration: InputDecoration(
                  labelText: title,
                  hintText: hint,
                  border: const OutlineInputBorder()),
              keyboardType: keyboard,
              autofillHints: autofillHints,
              inputFormatters: inputFormatters,
              maxLength: maxLength,
              validator: validate ??
                  (v) => required && (v ?? '').trim().isEmpty
                      ? 'Required'
                      : null));
  @override
  Widget build(BuildContext context) => Scaffold(
      appBar: AppBar(title: const Text('Wolly account')),
      body: ListView(padding: const EdgeInsets.all(24), children: [
        if (account != null) ...[
          Text('Welcome, ${account!.firstName}',
              style: Theme.of(context).textTheme.headlineMedium),
          Text('${account!.email} — verified'),
          const Text(
              'Your reader account is ready. Reader content features are being rebuilt. Creator access is not activated by registration.'),
          FilledButton(
              onPressed: busy
                  ? null
                  : () => run(() async {
                        await api.logout();
                        if (mounted) {
                          setState(() {
                            account = null;
                            challenge = null;
                            login = true;
                            timer?.cancel();
                            code.clear();
                          });
                        }
                      }),
              child: const Text('Sign out')),
        ] else
          Form(
              key: form,
              child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text(
                        challenge != null
                            ? 'Verify your email'
                            : login
                                ? 'Sign in with email'
                                : 'Create your account',
                        style: Theme.of(context).textTheme.headlineMedium),
                    if (challenge != null) ...[
                      Text(
                          'If this email is eligible${login ? ' for sign in' : ''}, a six-digit code will be sent to ${email.text}. Check your email and spam folder. Use the latest code.'),
                      Text(remaining > 0
                          ? 'Code expires in ${remaining ~/ 60}:${(remaining % 60).toString().padLeft(2, '0')}'
                          : 'Your code has expired. Request a new code for the same email address.'),
                      field('Verification code', code,
                          keyboard: TextInputType.number,
                          maxLength: 6,
                          autofillHints: const [AutofillHints.oneTimeCode],
                          inputFormatters: [
                            FilteringTextInputFormatter.digitsOnly
                          ],
                          validate: (v) =>
                              RegExp(r'^[0-9]{6}$').hasMatch(v ?? '')
                                  ? null
                                  : 'Enter the six-digit code'),
                      FilledButton(
                          onPressed: busy || blocked || remaining == 0
                              ? null
                              : () => run(() async {
                                    if (!form.currentState!.validate()) {
                                      return;
                                    }
                                    final value =
                                        await api.verify(challenge!, code.text);
                                    if (mounted) {
                                      setState(() {
                                        account = value;
                                        timer?.cancel();
                                        code.clear();
                                        challenge = null;
                                      });
                                    }
                                  }),
                          child: const Text('Verify and continue')),
                      TextButton(
                          onPressed: busy || cooldown > 0
                              ? null
                              : () => run(() async {
                                    final value = await api.resend(challenge!);
                                    if (mounted) {
                                      setState(() {
                                        acceptChallenge(value);
                                      });
                                    }
                                  }),
                          child: Text(cooldown > 0
                              ? 'Resend in ${cooldown}s'
                              : 'Resend code')),
                      TextButton(
                          onPressed: busy
                              ? null
                              : () => setState(() {
                                    challenge = null;
                                    timer?.cancel();
                                    error = null;
                                    code.clear();
                                  }),
                          child: const Text('Change email')),
                    ] else ...[
                      if (!login) ...[
                        field('First name', first),
                        field('Last name', last),
                        field('Date of birth', dob,
                            hint: 'YYYY-MM-DD',
                            keyboard: TextInputType.datetime)
                      ],
                      field('Email', email,
                          keyboard: TextInputType.emailAddress,
                          autofillHints: const [AutofillHints.email],
                          validate: (v) => RegExp(r'^[^\s@]+@[^\s@]+\.[^\s@]+$')
                                  .hasMatch((v ?? '').trim())
                              ? null
                              : 'Enter a valid email address'),
                      if (!login) ...[
                        field('Phone country (optional)', country,
                            required: false, maxLength: 2, hint: 'GH'),
                        field('Phone number (optional)', phone,
                            required: false,
                            keyboard: TextInputType.phone,
                            hint: '+233…')
                      ],
                      FilledButton(
                          onPressed: busy
                              ? null
                              : () => run(() async {
                                    if (!form.currentState!.validate()) {
                                      return;
                                    }
                                    final value = login
                                        ? await api.signIn(email.text.trim())
                                        : await api.register({
                                            'firstName': first.text,
                                            'lastName': last.text,
                                            'dateOfBirth': dob.text,
                                            'email': email.text.trim(),
                                            'phoneNumber': phone.text,
                                            'phoneCountry': country.text
                                          });
                                    if (mounted) {
                                      setState(() {
                                        acceptChallenge(value);
                                      });
                                    }
                                  }),
                          child:
                              Text(busy ? 'Please wait…' : 'Send email code')),
                      TextButton(
                          onPressed: busy
                              ? null
                              : () => setState(() => login = !login),
                          child: Text(login
                              ? 'Create account'
                              : 'Already registered? Sign in')),
                    ],
                  ])),
        if (error != null)
          Text(error!,
              style: TextStyle(color: Theme.of(context).colorScheme.error)),
      ]));
}
