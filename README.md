# Signal Capture

> **Secure, enterprise-grade Signal client built for scalable messaging infrastructure.**

A containerized Signal client powered by signal-cli-rest-api, designed for enterprise backends with secure message streaming, webhook integration, and per-user deployment capabilities.  

# Comma Compliance Signal Capture Policy Statement / Use Policy

## Why This Exists

This project provides an open-source tool for capturing Signal messages in a secure, transparent, and privacy-conscious manner, designed for users or organizations who explicitly choose to retain their own communication history for compliance, legal, or organizational reasons.

We respect that Signal was built for private, non-retained communication and not for workplace use, but the reality is that people still use it in business settings. This tool is for those situations where archiving is necessary and everyone involved understands what that means.

## Respect for Signal's Privacy Model

Signal was built to protect your privacy, and we respect that. This capture tool:

- Does not interfere with Signal's core infrastructure, encryption, or protocols.
- Does not weaken or bypass end-to-end encryption.
- Only works if the device owner gives permission.
- Operates entirely outside of the Signal app and ecosystem.

We are not affiliated with Signal and do not represent this tool as an official extension of the Signal platform.

This tool does not modify Signal clients, servers, protocols, or end‑to‑end encryption. It operates solely on data the authorized device owner can already access.

## User Consent & Control

This tool is designed with user consent and data ownership as core principles:

- Only the device owner or an authorized user can initiate or configure archiving.
- Data access occurs through clearly defined, user-enabled methods.
- While the tool supports automatic uploads for regulatory compliance, data is only sent to storage destinations that have been approved by the user or established by their organization.
- No data is transmitted to external services outside of those intended and authorized storage endpoints.
- Users and organizations are fully responsible for how they use this tool, including where archived data is stored, how it's protected, and whether it is shared.

Use of this tool may violate Signal's Terms of Service if it is used to capture conversations without proper authority or consent. You are solely responsible for confirming legal and contractual eligibility.

## Transparency & Auditability

This project is fully open-source and licensed under the GPLv3, which means anyone can read the code, review its functionality, and suggest improvements.

Contributions are welcome, especially those that enhance security, auditability, and user access control.

We encourage independent audits and feedback to ensure the tool aligns with the privacy and security expectations of both users and the broader community.

## Disclaimers

- The tool is intended for transparent, authorized use, not for surveillance or covert monitoring.
- It is designed for regulated or informed use in professional settings where communication retention is necessary and explicitly understood by all parties.
- Using this tool may violate the terms of use of Signal if used without consent or improperly. Users assume full responsibility.

## Our Commitment

We believe people should be able to manage their own data without giving up their privacy. Our goal is to make useful, ethical tools for organizations that need to follow rules without betraying the trust and values that Signal stands for.

We believe users should have agency over their data without compromising privacy. Our goal is to provide transparent, ethical tools that empower organizations to meet legitimate compliance requirements while still respecting the privacy values that Signal represents.

---

## Key Features

- User-specific Docker containers with complete isolation.
- Real-time encrypted message streaming.
- Supports scalable batch processing.

## Quick Start

Start a container:
```bash
$ docker compose up --build
```

## Configurations

Please set up docker environment variables. `WEBSOCKET_URL`, `WEBHOOK_URL`, `SIGNAL_PRIVATE_KEY`, `SIGNAL_PUBLIC_KEY` and `APP_PUBLIC_KEY` are required: the client refuses to start without them, and `docker compose up` stops with an error until they are set.

The client also refuses to start when:

- `WEBSOCKET_URL` does not use `wss://` or `WEBHOOK_URL` does not use `https://`. For local development only, set `ALLOW_INSECURE_TRANSPORT=true` to allow `ws://` and `http://`.
- A key is not standard base64 or does not decode to exactly 32 bytes.

```env
JOB_ID=unique-session-identifier
WEBSOCKET_URL=wss://your-app/cable?token=your-token

# Cryptographic keys: standard base64, 32 bytes each
SIGNAL_PRIVATE_KEY=your-signal-private-key
SIGNAL_PUBLIC_KEY=your-signal-public-key
APP_PUBLIC_KEY=your-app-public-key

# Webhook Delivery
WEBHOOK_URL=https://your-app/webhooks/incoming/signal_webhooks

# Local development only: allow ws:// and http:// URLs
# ALLOW_INSECURE_TRANSPORT=true

# Batch Processing
BATCH_SIZE=50

# REST control API
# The API can send messages as the enrolled account and unlink the device.
# It listens on 127.0.0.1 by default. To listen anywhere else (for example
# 0.0.0.0 inside Docker so a published port works), API_TOKEN is required and
# every request except GET /v1/health must send
# "Authorization: Bearer <API_TOKEN>". The process refuses to start otherwise.
LISTEN_ADDR=127.0.0.1
API_TOKEN=
```

## Documentation & Usage

### API Reference
The Swagger API documentation can be found here. If you prefer a simple text file based API documentation have a look here.

## Architecture Diagram

```
                                       ┌─────────────────────────────────────────────┐
                                       │               CI/CD Pipeline                │
                                       │               GitHub Actions                │
                                       └────────────────────┬────────────────────────┘
                                                            │ Auto Deploy
                                                            ▼
                                        ┌──────────────────────────────────────────────┐
                                        │             Docker Container (Go)            │
                                        │  ┌──────────────────────────────────────┐    │
                                        │  │          signal-cli                  │    │
                                        │  │     (Signal Protocol API)            │    │
                                        │  └──────────────────────────────────────┘    │
┌─────────────────┐                     │  ┌──────────────────────────────────────┐    │
│     Signal      │                     │  │           Your Crypto Layer          │    │
│   Mobile App    │◄───────────────────►│  │   XChaCha20 + Ed25519 + Curve25519   │    │
└─────────────────┘                     │  │     (Additional Encryption)          │    │
         ▲                              │  └──────────────────────────────────────┘    │
         │                              └───────────────────┬──────────────────────────┘
         │ Messages                                         │
         ▼                                ┌─────────────────┼────────────────────────┐
                                          │                 │                        │
                                          ▼                 ▼                        ▼
                               ┌──────────────────┐    ┌──────────────────┐    ┌──────────────────┐
                               │     WebSocket    │    │     Webhook      │    │      Local       │
                               │     Real-time    │    │     HTTP POST    │    │   Storage        │
                               │     Streaming    │    │     Delivery     │    │   & Sessions     │
                               └─────────┬────────┘    └─────────┬────────┘    └──────────────────┘
                                         │                       │
                                         └───────────┬───────────┘
                                                     │
                                                     ▼
                                           ┌─────────────────────┐
                                           │     Your App        │
                                           │     Backend         │
                                           │                     │
                                           │ • Message Processing│
                                           │ • Business Logic    │
                                           │ • User Management   │
                                           │ • Contact Sync      │
                                           └─────────────────────┘
                                                      │
                                                      ▼
                                             ┌─────────────────────┐
                                             │      Your App       │
                                             │      Backend        │
                                             │                     │
                                             │ • Message Processing│
                                             │ • Business Logic    │
                                             │ • User Management   │
                                             │ • Contact Sync      │
                                             └─────────────────────┘
```

This capture tool operates as a secure bridge between Signal CLI and your enterprise infrastructure, ensuring message delivery through multiple channels with full encryption support.

## Security

Report security issues privately to security@commacompliance.com. See our [Security Policy](./SECURITY.md) for what to send and what we do not treat as a security report.


## Roadmap

**FIPS Compliance**: A --fips flag is coming soon for FIPS supported encryption protocols but our current crypto stack is already safer. Unlike FIPS, we use modern, misuse-resistant algorithms, such as XChaCha20 and Ed25519 that offer better real-world security.

## Deployment

### CI/CD Pipeline
Automated builds are triggered by changes in the `signal-client/` directory:
- **Workflow**: `.github/workflows/ci-signal-client.yml`
- **Registry**: GitHub Container Registry (GHCR)

## Contributing

We welcome contributions! Please see our [Contributing Guidelines](CONTRIBUTING.md) for details.  

## Support

- **Enterprise Support**: contact@commacompliance.com