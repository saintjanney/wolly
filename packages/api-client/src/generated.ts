// Generated from contracts/openapi/wolly.v1.json. Do not edit.
export type Capability = { id: string; enabled: boolean };
export type CapabilitiesEnvelope = { data: { contractVersion: "v1"; modules: Array<Capability> } };
export type LivenessEnvelope = { data: { status: "live" } };
export type ErrorEnvelope = { error: { code: string; message: string } };
export type RegistrationRequest = { firstName: string; lastName: string; dateOfBirth: string; email: string; phoneNumber?: string; phoneCountry?: string };
export type Account = { id: string; firstName: string; lastName: string; dateOfBirth: string; email: string; phoneNumber: string; phoneCountry: string; accountId: string; readerProfileId: string; emailVerified: boolean; creatorEnabled: boolean };
export type ChallengeEnvelope = { data: { challengeId: string; expiresInSeconds: number } };
export type AccountEnvelope = { data: Account };
export type VerificationEnvelope = { data: { account: Account; expiresInSeconds: number; sessionToken?: string } };
export type EmailRequest = { email: string };
export type ResendRequest = { challengeId: string };
export type VerificationRequest = { challengeId: string; code: string; client?: string };
export type LogoutRequest = {  };
export type LogoutEnvelope = { data: { signedOut: boolean } };
