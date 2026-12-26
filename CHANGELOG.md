# Changelog

## [0.4.4](https://github.com/BlackDark/px-go/compare/v0.4.3...v0.4.4) (2026-12-26)


### Bug Fixes

* **cli:** fail --install and --uninstall outside Windows ([#83](https://github.com/BlackDark/px-go/issues/83)) ([072b7cc](https://github.com/BlackDark/px-go/commit/072b7cc09a6cd5ed5769e3c43be9dde7e9fad4b1))


### Documentation

* fix auth claims, drop one-off perf reports, trim test comments ([#82](https://github.com/BlackDark/px-go/issues/82)) ([5a5f6be](https://github.com/BlackDark/px-go/commit/5a5f6be8de6cc9e37e0e9a51584fca6ad2680918))
* use gateway and allow for Docker bridge and WSL2 NAT clients ([#84](https://github.com/BlackDark/px-go/issues/84)) ([39586fc](https://github.com/BlackDark/px-go/commit/39586fc9207d1dc9caeccbbe42af0e50bc3b9612))

## [0.4.3](https://github.com/BlackDark/px-go/compare/v0.4.2...v0.4.3) (2026-12-20)


### Bug Fixes

* **auth:** fix Kerberos proxy SPN, Digest quoted params, and Windows SSPI UTF-16 lengths ([00c9f91](https://github.com/BlackDark/px-go/commit/00c9f91d85caaf73ce0fdb60d6d883d62daff02c))
* **clientauth:** enforce configured auth methods and fix Digest verification ([84aad98](https://github.com/BlackDark/px-go/commit/84aad98cb43b256ab190239e9c2552fa19b00b1d))
* **deps:** update module github.com/zalando/go-keyring to v0.2.9 ([#79](https://github.com/BlackDark/px-go/issues/79)) ([3473111](https://github.com/BlackDark/px-go/commit/3473111111bf2621c49fef34a275837a89f6460c))
* **deps:** update module golang.org/x/term to v0.49.0 ([#73](https://github.com/BlackDark/px-go/issues/73)) ([3e1e6c5](https://github.com/BlackDark/px-go/commit/3e1e6c5e83249eb73827b56fa0b1ad85069b59f6))
* **network:** avoid IPv6 panics, support hyphenated hosts, and skip DNS without IP rules ([4089449](https://github.com/BlackDark/px-go/commit/4089449dfc495921c7223d6f0111f2cd7559427d))
* **proxy:** fix upstream body truncation, CONNECT leaks/timeouts, and control path hijacking ([f8b6103](https://github.com/BlackDark/px-go/commit/f8b61033aa43615bacace18d6f54cbde2b39de98))


### Documentation

* add SECURITY.md, CONTRIBUTING.md, and align AGENTS.md and README ([de5c1a5](https://github.com/BlackDark/px-go/commit/de5c1a55d022c77521fbd31d96620f14c28a241d))

## [0.4.2](https://github.com/BlackDark/px-go/compare/v0.4.1...v0.4.2) (2026-11-15)


### Bug Fixes

* **ci:** zizmor action v0.8.1 knows zizmor 1.32.0 ([9723b75](https://github.com/BlackDark/px-go/commit/9723b75cabb502c49ae20b639bf246b281f86929))
* **deps:** update all minor updates ([#43](https://github.com/BlackDark/px-go/issues/43)) ([104a446](https://github.com/BlackDark/px-go/commit/104a44659011f65c22d4d0ea040c0243b381bbc4))
* **deps:** update all minor updates ([#48](https://github.com/BlackDark/px-go/issues/48)) ([7296401](https://github.com/BlackDark/px-go/commit/72964016c01b3ed91810e0aedd744e9221b866d0))


### Refactoring

* split config loading, saving, and logging ([fb7fa1a](https://github.com/BlackDark/px-go/commit/fb7fa1a2f03d629aa17beb617d7ba8eb132778c0))


### Documentation

* AGENTS.md from agent-presets template, CLAUDE.md imports it ([40435d0](https://github.com/BlackDark/px-go/commit/40435d0c51f40d644867306bd8966a7c3a023458))
* record the mise workflow and the release-please flow ([c7df758](https://github.com/BlackDark/px-go/commit/c7df758e09eff629b1f94e5c42e595ad64a5f21d))
* stop the readme footer rendering twice ([6be16e8](https://github.com/BlackDark/px-go/commit/6be16e866ef83469b9268be2680a44014e24965c))
