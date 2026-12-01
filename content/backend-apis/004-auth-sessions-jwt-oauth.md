---
id: backend-apis-004
slug: auth-sessions-jwt-oauth
title: "Auth: sessions, JWTs & OAuth"
topic: backend-apis
format: quiz
level: mid
tags: [authentication, jwt, oauth, sessions, security]
estimated_minutes: 3
questions:
  - prompt: What is the main operational downside of long-lived, stateless JWT access tokens?
    kind: mcq
    options:
      - "They can't easily be revoked before they expire"
      - "They can't contain user ids"
      - "They are always unencrypted on the wire"
      - "They need a database lookup on every request"
    answer: "They can't easily be revoked before they expire"
    explanation: >-
      A signed JWT stays valid until `exp` because the server doesn't look it up. Logging out or
      banning a user doesn't kill it. Keep access tokens short-lived (minutes), use refresh tokens
      you can revoke, or keep a denylist, which adds back some of the state JWTs were meant to avoid.
  - prompt: Which OAuth 2.0 flow should a single-page app or mobile app use to sign users in?
    kind: mcq
    options:
      - "Authorization code with PKCE"
      - "Implicit flow"
      - "Client credentials"
      - "Resource owner password credentials"
    answer: "Authorization code with PKCE"
    explanation: >-
      Public clients can't keep a client secret, so PKCE binds the authorisation code to a secret
      the app generated for that login. The implicit flow is deprecated because it returns tokens in
      the URL. Client credentials is for service-to-service calls with no user.
  - prompt: Which cookie attribute stops JavaScript from reading a session cookie, limiting what an XSS bug can steal?
    kind: short
    answer: "HttpOnly"
    accept: ["http-only", "http only"]
    explanation: >-
      HttpOnly cookies are sent with requests but are hidden from `document.cookie`. Combine it with
      `Secure` (HTTPS only) and `SameSite=Lax` or `Strict`, which also blocks most cross-site request
      forgery.
  - prompt: Your API verifies JWTs. Which check is essential to avoid a well-known class of forged tokens?
    kind: mcq
    options:
      - "Pin the expected algorithm and key; never trust the token's own alg header (e.g. \"none\")"
      - "Check the token is shorter than 1 KB"
      - "Base64-decode the payload and compare the user id"
      - "Make sure the token has three dots"
    answer: "Pin the expected algorithm and key; never trust the token's own alg header (e.g. \"none\")"
    explanation: >-
      Attackers have forged tokens with `alg: none`, or by switching RS256 to HS256 and signing with
      the public key as an HMAC secret. Verify with the algorithm and key you expect, then check
      `exp`, `iss` and `aud`.
  - prompt: How should a server store user passwords?
    kind: mcq
    options:
      - "With a slow, salted password hash like Argon2id or bcrypt"
      - "SHA-256 of the password"
      - "Encrypted with AES so support can recover them"
      - "Plain text in a restricted table"
    answer: "With a slow, salted password hash like Argon2id or bcrypt"
    explanation: >-
      Password hashes are deliberately slow and salted so a stolen table can't be cracked quickly or
      with precomputed tables. Fast hashes like SHA-256 can be tried billions of times a second on
      GPUs, and anything reversible means a breach exposes every password.
---

Getting identity right without inventing your own crypto.
