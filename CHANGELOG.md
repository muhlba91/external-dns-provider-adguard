# Changelog

## [12.0.1](https://github.com/muhlba91/external-dns-provider-adguard/compare/v12.0.0...v12.0.1) (2027-01-02)


### Miscellaneous Chores

* **deps:** update dependency goreleaser to v2.20.7 ([f72c804](https://github.com/muhlba91/external-dns-provider-adguard/commit/f72c804ab39e60119fba537e6eec270bb3cf288c))
* **deps:** update dependency rumdl to v0.4.4 ([802e672](https://github.com/muhlba91/external-dns-provider-adguard/commit/802e6721d8f8dc2b7de4b14c2d7ed5cfb4b823dd))
* **deps:** update dependency rumdl to v0.4.5 ([46346ed](https://github.com/muhlba91/external-dns-provider-adguard/commit/46346edf22e88b8df37738be10c3856f9dafa8c3))
* **deps:** update dependency rumdl to v0.5.0 ([301ab10](https://github.com/muhlba91/external-dns-provider-adguard/commit/301ab100563cec45964678b2dd9ddda64bb5a2fa))
* **deps:** update jdx/mise-action action to v5.7.0 ([23f9131](https://github.com/muhlba91/external-dns-provider-adguard/commit/23f91310c8a7d3e2117d6f6636aec60c0ec9617e))
* **deps:** update jdx/mise-action action to v5.7.1 ([af87f10](https://github.com/muhlba91/external-dns-provider-adguard/commit/af87f10b46b9ddeab216033cb82ce1700c105d4a))
* **deps:** update jdx/mise-action action to v5.8.0 ([8d95234](https://github.com/muhlba91/external-dns-provider-adguard/commit/8d95234abb0522062b3d33279808bbdb7b8f93ae))
* **deps:** update jdx/mise-action action to v5.9.0 ([84a1d75](https://github.com/muhlba91/external-dns-provider-adguard/commit/84a1d75eb4a3dd8ee37458df943a0117762d2e56))
* **deps:** update jdx/mise-action action to v5.9.1 ([1c3609a](https://github.com/muhlba91/external-dns-provider-adguard/commit/1c3609a25df284bb469f53412d39bd274975b89e))

## [12.0.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v11.2.2...v12.0.0) (2026-12-21)


### ⚠ BREAKING CHANGES

* escapes TXT rules, enforces strict URL validation, defaults HTTP timeouts, updates LOG_FORMAT and header status codes

### Features

* separate health probes; harden validation ([f0469f9](https://github.com/muhlba91/external-dns-provider-adguard/commit/f0469f902d8f7f54359f7c9f69854cd0d22f2652))


### Bug Fixes

* enforce domain filtering across instances ([93edbf0](https://github.com/muhlba91/external-dns-provider-adguard/commit/93edbf02dfce29bbcaa948803a48da2d8f55f7f5))
* harden client timeouts and credentials ([158a944](https://github.com/muhlba91/external-dns-provider-adguard/commit/158a944d520758f8a7b5c028afad67d64fca5345))
* harden server handlers and logging ([870c631](https://github.com/muhlba91/external-dns-provider-adguard/commit/870c63115d5c5bf1c92f63fba84984c0cdc18b6b))
* reject empty endpoint targets ([4a1f4bd](https://github.com/muhlba91/external-dns-provider-adguard/commit/4a1f4bdd797c6ea241412d4e0f1fd2506381244d))
* validate and isolate filtering rules ([fc0d794](https://github.com/muhlba91/external-dns-provider-adguard/commit/fc0d794ab9801c14e3c894fac046836d61e163b1))


### Miscellaneous Chores

* adopt strict lint config ([173ae9c](https://github.com/muhlba91/external-dns-provider-adguard/commit/173ae9c10a947a06e9913c63620943d5854f0b96))
* **ci:** add lint jobs; tighten permissions ([d9612a9](https://github.com/muhlba91/external-dns-provider-adguard/commit/d9612a9c0b7b3362bc411f842d080246b486f46f))
* **ci:** cache build artifacts and trim steps ([707449f](https://github.com/muhlba91/external-dns-provider-adguard/commit/707449f7c07357601a39cbfd62dd42badccf8cca))
* **ci:** harden workflows and image signing ([f3e4062](https://github.com/muhlba91/external-dns-provider-adguard/commit/f3e40621b180e10715c3f592451a7d8b3cfab6f7))
* **ci:** keep coverage tool at latest ([80f481c](https://github.com/muhlba91/external-dns-provider-adguard/commit/80f481cb3e3252e4d66e63690558783186c43732))
* **deps:** update dependency rumdl to v0.4.2 ([ed8dba2](https://github.com/muhlba91/external-dns-provider-adguard/commit/ed8dba2327215b9b1d51209f44918bf83e2f5f47))
* **deps:** update dependency rumdl to v0.4.3 ([fb367ef](https://github.com/muhlba91/external-dns-provider-adguard/commit/fb367ef079081e71bf0168a3149dfe559d8fd806))
* **deps:** update github/codeql-action action to v4.39.7 ([d31b68e](https://github.com/muhlba91/external-dns-provider-adguard/commit/d31b68ed25d92de57c117a067f0ddf4511a6b26e))
* **deps:** update golang.org/x/exp digest to 2c960c7 ([d31bd3c](https://github.com/muhlba91/external-dns-provider-adguard/commit/d31bd3caad14d162c87033dc4ad713fd18330df1))
* **deps:** update golang.org/x/exp digest to b7a3c82 ([f8a63d8](https://github.com/muhlba91/external-dns-provider-adguard/commit/f8a63d8d52d4718aad968065392bfbe435577837))
* **deps:** update golang.org/x/exp digest to c46b427 ([cc3f107](https://github.com/muhlba91/external-dns-provider-adguard/commit/cc3f1074646b556e8cd48383d5dafb5b698f916d))
* **deps:** update golang.org/x/exp digest to d2ce13e ([2794ce7](https://github.com/muhlba91/external-dns-provider-adguard/commit/2794ce7ba6eaff3831b9888209ee8e155493e5e7))
* **deps:** update golang.org/x/exp digest to e646087 ([17ef0c2](https://github.com/muhlba91/external-dns-provider-adguard/commit/17ef0c2f0be0a69a6a2a2f78a4ba78143a50a41a))
* **deps:** update golangci/golangci-lint-action action to v10 ([dc37cb8](https://github.com/muhlba91/external-dns-provider-adguard/commit/dc37cb886b930cbf94a86913184bb102026c78f9))
* **deps:** update googleapis/release-please-action digest to 27f1e90 ([dc2de63](https://github.com/muhlba91/external-dns-provider-adguard/commit/dc2de63d17ea93ae12d02d889695886325b12a5d))
* **deps:** update googleapis/release-please-action digest to 551209b ([3d1cbd0](https://github.com/muhlba91/external-dns-provider-adguard/commit/3d1cbd072c4056c50383cd8ecfe8e60fb82b1224))
* **deps:** update jdx/mise-action action to v5.6.1 ([65f8e11](https://github.com/muhlba91/external-dns-provider-adguard/commit/65f8e118d212cd8b999b18d075e5876ff10afb72))
* **deps:** update jdx/mise-action action to v5.6.2 ([c4b49e8](https://github.com/muhlba91/external-dns-provider-adguard/commit/c4b49e8e042dbe1b3054d2949db7e843d2f57354))
* **deps:** update step-security/harden-runner action to v2.24.1 ([f4b2984](https://github.com/muhlba91/external-dns-provider-adguard/commit/f4b29848811c79b34af1ee5d4a500ead891541f1))

## [11.2.2](https://github.com/muhlba91/external-dns-provider-adguard/compare/v11.2.1...v11.2.2) (2026-12-11)


### Miscellaneous Chores

* **ci:** add actionlint job ([27f4be2](https://github.com/muhlba91/external-dns-provider-adguard/commit/27f4be2f48f225bea7429f685f5388f7c5ff0009))
* **deps:** update actions/dependency-review-action action to v5.0.1 ([fb5464b](https://github.com/muhlba91/external-dns-provider-adguard/commit/fb5464b63c95d0ec274c83b04438d798a0a63aa0))
* **deps:** update actions/setup-go action to v7.1.0 ([7646e5f](https://github.com/muhlba91/external-dns-provider-adguard/commit/7646e5faa936554aaaf33728a6397e428f3992d3))
* **deps:** update anchore/sbom-action action to v0.24.4 ([a610eda](https://github.com/muhlba91/external-dns-provider-adguard/commit/a610eda8c4eebf99bfc5411acb9d953e5241afc3))
* **deps:** update dependency go to v1.27.5 ([433ae94](https://github.com/muhlba91/external-dns-provider-adguard/commit/433ae94f27657e8cbf8379d8b5a2f27c5a23684c))
* **deps:** update dependency golangci-lint to v2.16.0 ([631cea4](https://github.com/muhlba91/external-dns-provider-adguard/commit/631cea450697cca3635bce2e13c23358945d8f34))
* **deps:** update dependency goreleaser to v2.20.2 ([5cd612f](https://github.com/muhlba91/external-dns-provider-adguard/commit/5cd612f324ff8a803103928f3ff87aeff1f0adce))
* **deps:** update dependency goreleaser to v2.20.3 ([94554a8](https://github.com/muhlba91/external-dns-provider-adguard/commit/94554a85c81add720b332a9429e3320bb56a5cf0))
* **deps:** update dependency goreleaser to v2.20.4 ([7f5bd58](https://github.com/muhlba91/external-dns-provider-adguard/commit/7f5bd58d21ff44ce8ad9c32c2e807cb502ac8a7d))
* **deps:** update dependency goreleaser to v2.20.5 ([c773eab](https://github.com/muhlba91/external-dns-provider-adguard/commit/c773eab65ce684c5c22aebdedb4f62cff9faf1ee))
* **deps:** update dependency goreleaser to v2.20.6 ([9551e38](https://github.com/muhlba91/external-dns-provider-adguard/commit/9551e38d490a35e42c8f9a62a91ea8161726a7c1))
* **deps:** update dependency rumdl to v0.3.11 ([d6072bd](https://github.com/muhlba91/external-dns-provider-adguard/commit/d6072bda464946e663e955ad2faa1e21c0a86959))
* **deps:** update dependency rumdl to v0.4.0 ([e40d108](https://github.com/muhlba91/external-dns-provider-adguard/commit/e40d1087873b95a86d081fe36cba4a59b30bd3c6))
* **deps:** update dependency rumdl to v0.4.1 ([54be254](https://github.com/muhlba91/external-dns-provider-adguard/commit/54be254996fe255a8166bc8fa5b382354999ef8a))
* **deps:** update github/codeql-action action to v4.39.4 ([c5afa0a](https://github.com/muhlba91/external-dns-provider-adguard/commit/c5afa0a80440d335de513fd7d5687e91d2c3f698))
* **deps:** update github/codeql-action action to v4.39.5 ([d2071c1](https://github.com/muhlba91/external-dns-provider-adguard/commit/d2071c145224f818a92eda8f733c419da4eb293c))
* **deps:** update github/codeql-action action to v4.39.6 ([baec53b](https://github.com/muhlba91/external-dns-provider-adguard/commit/baec53bc35d6c5a94dd9b99876e8392f55d63a59))
* **deps:** update go dependencies ([e595c30](https://github.com/muhlba91/external-dns-provider-adguard/commit/e595c30f3772917f1dcbbb09aec436156230e713))
* **deps:** update golang.org/x/exp digest to 2791e40 ([0ff2135](https://github.com/muhlba91/external-dns-provider-adguard/commit/0ff2135fc630cfdfd7f72360f3a3fbaf6913f87c))
* **deps:** update golang.org/x/exp digest to 32bfc67 ([be53861](https://github.com/muhlba91/external-dns-provider-adguard/commit/be53861eb5d3cc189146740e754d33aebad998e6))
* **deps:** update golang.org/x/exp digest to 7640f1e ([ad55dfa](https://github.com/muhlba91/external-dns-provider-adguard/commit/ad55dfaca650a13a62e5bd4bded781986721a4fa))
* **deps:** update golang.org/x/exp digest to 7693177 ([c2e00a2](https://github.com/muhlba91/external-dns-provider-adguard/commit/c2e00a28ee29a3e2820bd676771e1e03c1854ab7))
* **deps:** update golang.org/x/exp digest to 7a49493 ([5a1f932](https://github.com/muhlba91/external-dns-provider-adguard/commit/5a1f9329b0a174bb9fde21f396b243120a11ad70))
* **deps:** update golang.org/x/exp digest to 8801fbd ([329762c](https://github.com/muhlba91/external-dns-provider-adguard/commit/329762c7d07fcd082a712498c461b85e20f811a3))
* **deps:** update golang.org/x/exp digest to b0c589a ([8e214bd](https://github.com/muhlba91/external-dns-provider-adguard/commit/8e214bd66d0ac38648306c9e7286ddf0493c47f9))
* **deps:** update golang.org/x/exp digest to b15d094 ([a3f6095](https://github.com/muhlba91/external-dns-provider-adguard/commit/a3f6095d55d3af9e24bc5640600047f0341603e1))
* **deps:** update golang.org/x/exp digest to b1bff2a ([40d73df](https://github.com/muhlba91/external-dns-provider-adguard/commit/40d73df9163d224bdb9eaad7c55caac20afbbb64))
* **deps:** update golang.org/x/exp digest to d10d3b4 ([66d5b0b](https://github.com/muhlba91/external-dns-provider-adguard/commit/66d5b0b997aa844811f3ad2f054e33b86dfd0826))
* **deps:** update golang.org/x/exp digest to d6646c5 ([f9f820b](https://github.com/muhlba91/external-dns-provider-adguard/commit/f9f820b5e78ec4db4255ae0e6b75b18df8e27f31))
* **deps:** update golang.org/x/exp digest to e1094ee ([f9d6afb](https://github.com/muhlba91/external-dns-provider-adguard/commit/f9d6afb700fc9f6042e6c5bb3a19c720490cc3a8))
* **deps:** update golang.org/x/exp digest to e397061 ([943d010](https://github.com/muhlba91/external-dns-provider-adguard/commit/943d01018e94e68c33a06258d27fb975fc460fc1))
* **deps:** update golang.org/x/exp digest to f63ec7c ([b8679d5](https://github.com/muhlba91/external-dns-provider-adguard/commit/b8679d5ba9fd2e48d03de604329b2401f22633a0))
* **deps:** update googleapis/release-please-action digest to 21a2b05 ([8207b5f](https://github.com/muhlba91/external-dns-provider-adguard/commit/8207b5f77d1c1e9581570d44f7fff00b6f5d844b))
* **deps:** update googleapis/release-please-action digest to 668c1de ([aaa74e4](https://github.com/muhlba91/external-dns-provider-adguard/commit/aaa74e449c80d3c1385488b5661c9c7d595da105))
* **deps:** update jdx/mise-action action to v5.2.10 ([63d3146](https://github.com/muhlba91/external-dns-provider-adguard/commit/63d31464bc7d33e5063ed0343cd0310fb7cd9470))
* **deps:** update jdx/mise-action action to v5.2.8 ([0e38aeb](https://github.com/muhlba91/external-dns-provider-adguard/commit/0e38aebb6697b849946116846f1af30ccaaa7902))
* **deps:** update jdx/mise-action action to v5.2.9 ([43094cd](https://github.com/muhlba91/external-dns-provider-adguard/commit/43094cd424d107d2f0b0b961b94c20b25f578efa))
* **deps:** update jdx/mise-action action to v5.3.0 ([3971477](https://github.com/muhlba91/external-dns-provider-adguard/commit/39714777842d256af61e425c947641657948da72))
* **deps:** update jdx/mise-action action to v5.4.0 ([079297a](https://github.com/muhlba91/external-dns-provider-adguard/commit/079297a8ba6df6a7344c65c09d449047c8366850))
* **deps:** update jdx/mise-action action to v5.5.0 ([8cd5d0b](https://github.com/muhlba91/external-dns-provider-adguard/commit/8cd5d0be8fa3a1e761e5140cefcc08cc16f55cd3))
* **deps:** update jdx/mise-action action to v5.6.0 ([6b5aa39](https://github.com/muhlba91/external-dns-provider-adguard/commit/6b5aa39bb8c448ddcfc37654e3cf85797e783c62))
* **deps:** update ossf/scorecard-action action to v2.6.0 ([33f9b7e](https://github.com/muhlba91/external-dns-provider-adguard/commit/33f9b7ef2a04208ff1f1b8783730b8d25972483d))
* **deps:** update sigstore/cosign-installer action to v4.1.4 ([54711db](https://github.com/muhlba91/external-dns-provider-adguard/commit/54711dbc9915f8277c4565edbbc597147dc579c1))
* **deps:** update step-security/harden-runner action to v2.23.0 ([16604a7](https://github.com/muhlba91/external-dns-provider-adguard/commit/16604a75d4835f68952bd835a3090c6c5c26f06e))
* **deps:** update step-security/harden-runner action to v2.24.0 ([b8fe29f](https://github.com/muhlba91/external-dns-provider-adguard/commit/b8fe29feb6c75c020743cb3eea2d8f315ee30952))
* remove all-contributors npm setup ([44da7d7](https://github.com/muhlba91/external-dns-provider-adguard/commit/44da7d79990a8f9dd342d31c6df56b39c9a96d9b))
* replace markdownlint with rumdl ([ce9ddc8](https://github.com/muhlba91/external-dns-provider-adguard/commit/ce9ddc8436d6fda1151cc7f9257a1f68f53e0617))
* update maintainer email ([e355003](https://github.com/muhlba91/external-dns-provider-adguard/commit/e3550033916db726dee954c9917ddd0a8f887130))
* update pre-commit config ([f9bfae4](https://github.com/muhlba91/external-dns-provider-adguard/commit/f9bfae465e7dc6c0152fb35272617a6c19fe760d))

## [11.2.1](https://github.com/muhlba91/external-dns-provider-adguard/compare/v11.2.0...v11.2.1) (2026-11-11)


### Bug Fixes

* **ci:** fix conform configuration ([6af1e8f](https://github.com/muhlba91/external-dns-provider-adguard/commit/6af1e8f31c3c58c5510186ee8f8025f8c129309c))


### Miscellaneous Chores

* **ci:** fix github workflow concurrency ([6c4ce05](https://github.com/muhlba91/external-dns-provider-adguard/commit/6c4ce0593378f06d37da0cc27f569b644c6ef7ff))
* **deps:** update actions/upload-artifact action to v7.0.2 ([f7425ed](https://github.com/muhlba91/external-dns-provider-adguard/commit/f7425ed1fbb066fce6f8e890b56c257c13c4145a))
* **deps:** update anchore/sbom-action action to v0.24.3 ([971df2d](https://github.com/muhlba91/external-dns-provider-adguard/commit/971df2de9aead106457b3f139a26426d43fda4c0))
* **deps:** update dependency go to v1.27.4 ([968d7f1](https://github.com/muhlba91/external-dns-provider-adguard/commit/968d7f150fe4adc822245613f47df51bfae5daac))
* **deps:** update dependency goreleaser to v2.20.0 ([626b770](https://github.com/muhlba91/external-dns-provider-adguard/commit/626b7708ff9e18f0e4c50808819920cd7173207f))
* **deps:** update dependency goreleaser to v2.20.1 ([822ca6e](https://github.com/muhlba91/external-dns-provider-adguard/commit/822ca6e256bc64e7a8ca296e66a7bcab10171bb7))
* **deps:** update docker/login-action action to v4.7.0 ([bb184d4](https://github.com/muhlba91/external-dns-provider-adguard/commit/bb184d444721d0dbc2c0dd8dd9f443cffe8f3944))
* **deps:** update docker/login-action action to v4.8.0 ([8993edb](https://github.com/muhlba91/external-dns-provider-adguard/commit/8993edba035218f6e357aed939b7cb4c60b7f9a6))
* **deps:** update github/codeql-action action to v4.38.2 ([713ef70](https://github.com/muhlba91/external-dns-provider-adguard/commit/713ef709bf0a487ac7f6f6de3edaf1c6ff65595c))
* **deps:** update github/codeql-action action to v4.38.3 ([81dae02](https://github.com/muhlba91/external-dns-provider-adguard/commit/81dae027eedfe8c70b6c74514c4c491c9d1a49d9))
* **deps:** update github/codeql-action action to v4.39.0 ([2a78901](https://github.com/muhlba91/external-dns-provider-adguard/commit/2a78901be4cfc29583d8c6c49f131b16a09d0f92))
* **deps:** update github/codeql-action action to v4.39.1 ([c8e3515](https://github.com/muhlba91/external-dns-provider-adguard/commit/c8e3515fb23cba92c23fb6b7c66bb14fb5ba3fce))
* **deps:** update github/codeql-action action to v4.39.3 ([a528548](https://github.com/muhlba91/external-dns-provider-adguard/commit/a5285487abb50fc72e25907b514f7b5fbfb9dcb7))
* **deps:** update golang.org/x/exp digest to 2ab7f3c ([b9c02ba](https://github.com/muhlba91/external-dns-provider-adguard/commit/b9c02ba266cd748c68a06a300c904ac6e478073d))
* **deps:** update golang.org/x/exp digest to 47ce03d ([f9ad5b8](https://github.com/muhlba91/external-dns-provider-adguard/commit/f9ad5b899b143cce4ec212b3c1b0b8b1d640ad4c))
* **deps:** update golang.org/x/exp digest to 7677206 ([609bf34](https://github.com/muhlba91/external-dns-provider-adguard/commit/609bf34491af11c1efc76af8313f693591d242c1))
* **deps:** update golang.org/x/exp digest to a52e3ae ([6394b62](https://github.com/muhlba91/external-dns-provider-adguard/commit/6394b6267143a0591e8c153f5bd09497245a0a50))
* **deps:** update golang.org/x/exp digest to ca0d7ba ([05dc8c4](https://github.com/muhlba91/external-dns-provider-adguard/commit/05dc8c4140dd5a22a859ac43ca50c54fa473b124))
* **deps:** update golang.org/x/exp digest to f0251eb ([2b04d7a](https://github.com/muhlba91/external-dns-provider-adguard/commit/2b04d7a7ee7caf26496a69a6a5f519de958a8281))
* **deps:** update golang.org/x/exp digest to f45ad48 ([72248fe](https://github.com/muhlba91/external-dns-provider-adguard/commit/72248fe1b705272d8b31d8a2e8b125a55f4eeab4))
* **deps:** update golang.org/x/exp digest to faecfb2 ([bb5aa11](https://github.com/muhlba91/external-dns-provider-adguard/commit/bb5aa11886a4bf6987a5f77c9f8f12d1bea9aae6))
* **deps:** update goreleaser/goreleaser-action action to v7.3.0 ([9eafe1f](https://github.com/muhlba91/external-dns-provider-adguard/commit/9eafe1f235707a2936ade685bb3f40a45cb9cbe9))
* **deps:** update jdx/mise-action action to v5.2.4 ([455c92d](https://github.com/muhlba91/external-dns-provider-adguard/commit/455c92dafa2b65effee37acdb429d4968fd41075))
* **deps:** update jdx/mise-action action to v5.2.5 ([1e3916d](https://github.com/muhlba91/external-dns-provider-adguard/commit/1e3916d1890e25efe9fcee7940004fe891aeaa27))
* **deps:** update jdx/mise-action action to v5.2.7 ([c12c202](https://github.com/muhlba91/external-dns-provider-adguard/commit/c12c202a02856e6ff9b05f838b9f369acbb3ddc4))
* **deps:** update module github.com/caarlos0/env/v11 to v11.4.2 ([795780d](https://github.com/muhlba91/external-dns-provider-adguard/commit/795780d588d98f0e127fc8d93e920536429aa6ee))
* **deps:** update module github.com/go-chi/chi/v5 to v5.4.0 ([3c31b00](https://github.com/muhlba91/external-dns-provider-adguard/commit/3c31b0064e821503b6a340b555f552fd804f4625))
* **deps:** update module github.com/go-chi/chi/v5 to v5.5.0 ([5451170](https://github.com/muhlba91/external-dns-provider-adguard/commit/5451170459941d81e5318d0a8409ecb13647ec9d))
* **deps:** update module github.com/prometheus/client_golang to v1.25.0 ([111e456](https://github.com/muhlba91/external-dns-provider-adguard/commit/111e4562f4934653f5741e4dda48e4bf4c9af27f))
* **deps:** update module sigs.k8s.io/external-dns to v0.24.0 ([fb5f19d](https://github.com/muhlba91/external-dns-provider-adguard/commit/fb5f19d782177dfae49137b21ee83347bc87b21d))
* **deps:** update ossf/scorecard-action action to v2.5.0 ([cbf1070](https://github.com/muhlba91/external-dns-provider-adguard/commit/cbf1070be95c08fb8156667c1f28cb26538142e7))
* **deps:** update siderolabs/conform action to v0.1.0-alpha.32 ([793e93c](https://github.com/muhlba91/external-dns-provider-adguard/commit/793e93c69b13e9a2616e7ed2ae21f80fbb45c113))
* **deps:** update siderolabs/conform action to v0.1.0-alpha.33 ([e45966c](https://github.com/muhlba91/external-dns-provider-adguard/commit/e45966c8a9b497784bde5e85c231e6a4741593b9))
* **deps:** update sigstore/cosign-installer action to v4.1.3 ([bc47ca7](https://github.com/muhlba91/external-dns-provider-adguard/commit/bc47ca70ff82f754e6d95cb4f79833aa3b76f02d))
* **deps:** update step-security/harden-runner action to v2.22.0 ([08ff45a](https://github.com/muhlba91/external-dns-provider-adguard/commit/08ff45a05ca0c39dd890d862c1a6e20037db9950))
* **deps:** update step-security/harden-runner action to v2.22.1 ([6efbec0](https://github.com/muhlba91/external-dns-provider-adguard/commit/6efbec022f1e836f4aab8c2ea170f4bafdedbf0f))
* **deps:** update step-security/harden-runner action to v2.22.2 ([eccab44](https://github.com/muhlba91/external-dns-provider-adguard/commit/eccab441b6ebe76cacda6186cb9b65ac625b36f3))
* **deps:** update step-security/harden-runner action to v2.22.3 ([8a57afd](https://github.com/muhlba91/external-dns-provider-adguard/commit/8a57afd026aeb179db2826616cb36f09e457b65f))
* **deps:** update step-security/harden-runner action to v2.22.4 ([60ffa3e](https://github.com/muhlba91/external-dns-provider-adguard/commit/60ffa3ed593090ea28c88f93d0d0296b986733df))
* migrate to mise ([0713c48](https://github.com/muhlba91/external-dns-provider-adguard/commit/0713c48a6753127b32a330384e7c6f0039a9cead))
* move conform hook to siderolabs ([bd67a29](https://github.com/muhlba91/external-dns-provider-adguard/commit/bd67a299af65cfc9821b92953428b3815f0cd1c7))

## [11.2.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v11.1.3...v11.2.0) (2026-09-19)


### Features

* upgrade go to v1.27.x ([b45f5e2](https://github.com/muhlba91/external-dns-provider-adguard/commit/b45f5e205d8a33d757125aa398165820ff4cff96))


### Miscellaneous Chores

* **deps:** update anchore/sbom-action action to v0.24.1 ([60b6fab](https://github.com/muhlba91/external-dns-provider-adguard/commit/60b6fabfb7ab676410bb87af9a6feffd2e544318))
* **deps:** update anchore/sbom-action action to v0.24.2 ([899496e](https://github.com/muhlba91/external-dns-provider-adguard/commit/899496eb5699ba536b43123320519cf65e1294ef))
* **deps:** update docker/setup-buildx-action action to v4.3.0 ([6fd3bd6](https://github.com/muhlba91/external-dns-provider-adguard/commit/6fd3bd65043dd1e5134018064da0e961cf1b3cc0))
* **deps:** update docker/setup-buildx-action action to v4.4.0 ([b883d7d](https://github.com/muhlba91/external-dns-provider-adguard/commit/b883d7d7b6dc952245a607bdb6315d4ebcf9eb27))
* **deps:** update docker/setup-buildx-action action to v4.4.1 ([6691c2f](https://github.com/muhlba91/external-dns-provider-adguard/commit/6691c2fc7dbc81aa9827b06d8a6db92e41bdf421))
* **deps:** update docker/setup-qemu-action action to v4.3.0 ([fc192ed](https://github.com/muhlba91/external-dns-provider-adguard/commit/fc192edbc185594fa442d255c1482226f8a7fd6d))
* **deps:** update docker/setup-qemu-action action to v4.4.0 ([6665ecc](https://github.com/muhlba91/external-dns-provider-adguard/commit/6665ecc73f739a122c5bd1c5c680272a1542d449))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to afa5c87 ([4c8bfad](https://github.com/muhlba91/external-dns-provider-adguard/commit/4c8bfadf44d05a2c570d6506a99d1017924c757a))
* **deps:** update github/codeql-action action to v4.37.8 ([889ac8e](https://github.com/muhlba91/external-dns-provider-adguard/commit/889ac8e967502677bdad2a79e01a0214ce0a41b0))
* **deps:** update github/codeql-action action to v4.37.9 ([212a4fa](https://github.com/muhlba91/external-dns-provider-adguard/commit/212a4fa53bb83ec89596d2408a86d3c7456e8d9a))
* **deps:** update github/codeql-action action to v4.38.0 ([14e2b8c](https://github.com/muhlba91/external-dns-provider-adguard/commit/14e2b8cca05361ff5a3622f46b4c0c3da98150a9))
* **deps:** update github/codeql-action action to v4.38.1 ([47d307c](https://github.com/muhlba91/external-dns-provider-adguard/commit/47d307c253594d7bc9643e72814ac621c395f425))
* **deps:** update golang.org/x/exp digest to 85c1c22 ([60272a8](https://github.com/muhlba91/external-dns-provider-adguard/commit/60272a80e00ac980d60197009353583a5720bd4f))
* **deps:** update golang.org/x/exp digest to ca53665 ([5adcece](https://github.com/muhlba91/external-dns-provider-adguard/commit/5adcece904a352d8701f9368b729ea878eab6162))
* **deps:** update golang.org/x/exp digest to e88cd73 ([7f4953d](https://github.com/muhlba91/external-dns-provider-adguard/commit/7f4953db626b95cfc2bdb89bec903a6fd62c1e91))
* **deps:** update hadolint/hadolint-action action to v3.5.0 ([64ef3be](https://github.com/muhlba91/external-dns-provider-adguard/commit/64ef3be31ec82eb5a09ea6d8bfcb78464e6e06f8))
* **deps:** update module github.com/go-chi/chi/v5 to v5.3.2 ([67f6f9d](https://github.com/muhlba91/external-dns-provider-adguard/commit/67f6f9db6a38995698d56849c41bfd2d0cbc3cac))
* **deps:** update module github.com/sirupsen/logrus to v1.10.1 ([e7a1f3a](https://github.com/muhlba91/external-dns-provider-adguard/commit/e7a1f3a759e7b935e534b8cac5fcdb17db0ee7c4))
* **deps:** update module github.com/sirupsen/logrus to v1.10.2 ([fa220f0](https://github.com/muhlba91/external-dns-provider-adguard/commit/fa220f044e8710ae1af672fea3779254baf4e467))
* **deps:** update module github.com/stretchr/testify to v1.12.0 ([cea30b8](https://github.com/muhlba91/external-dns-provider-adguard/commit/cea30b8304b26db220a56d4ad1179755cc871a2d))
* **deps:** update module github.com/stretchr/testify to v1.12.1 ([99464ef](https://github.com/muhlba91/external-dns-provider-adguard/commit/99464ef2ac8de816ae3295f882ae054e60410935))
* **deps:** update module sigs.k8s.io/external-dns to v0.22.0 ([8922429](https://github.com/muhlba91/external-dns-provider-adguard/commit/8922429967f39a6748585d7f7eddca3413a17bee))
* **deps:** update module sigs.k8s.io/external-dns to v0.23.0 ([5a17551](https://github.com/muhlba91/external-dns-provider-adguard/commit/5a175510fff219add0af4819eee73c14f22ca039))
* **deps:** update step-security/harden-runner action to v2.21.1 ([03247bb](https://github.com/muhlba91/external-dns-provider-adguard/commit/03247bbedc0045d8773e0f6f710b12b132717234))

## [11.1.3](https://github.com/muhlba91/external-dns-provider-adguard/compare/v11.1.2...v11.1.3) (2026-08-15)


### Bug Fixes

* fix release pipeline ([9c6b0fe](https://github.com/muhlba91/external-dns-provider-adguard/commit/9c6b0fef284eb8611d9d084b5b55bc88bb54bbbc))

## [11.1.2](https://github.com/muhlba91/external-dns-provider-adguard/compare/v11.1.1...v11.1.2) (2026-08-15)


### Bug Fixes

* fix golangci-lint errors; update dependencies ([6eac659](https://github.com/muhlba91/external-dns-provider-adguard/commit/6eac6598a599ef27875e8984fbad9c96a5af4647))


### Miscellaneous Chores

* **deps:** update actions/attest-build-provenance action to v4.1.1 ([b879f06](https://github.com/muhlba91/external-dns-provider-adguard/commit/b879f0642f05eb07b5229e55997eec9f3f429aa3))
* **deps:** update actions/attest-build-provenance action to v4.2.2 ([a98d043](https://github.com/muhlba91/external-dns-provider-adguard/commit/a98d0436584af70809273a349b5353c76a2a04cf))
* **deps:** update actions/checkout action to v6.0.3 ([f992267](https://github.com/muhlba91/external-dns-provider-adguard/commit/f99226743dd09736fdf6c1e3514b9c23ccaed73d))
* **deps:** update actions/checkout action to v7 ([3bca93c](https://github.com/muhlba91/external-dns-provider-adguard/commit/3bca93c94e03995c230c3f8290c4078265cc4ed7))
* **deps:** update actions/checkout action to v7.0.1 ([70deac6](https://github.com/muhlba91/external-dns-provider-adguard/commit/70deac6c1e39f7cce60af13fa6e8b2bd4ee0eefa))
* **deps:** update actions/checkout digest to 3d3c42e ([ddd0ded](https://github.com/muhlba91/external-dns-provider-adguard/commit/ddd0dedf757d49a3e0cdeaa2dc906b4bd345be64))
* **deps:** update actions/checkout digest to df4cb1c ([e970a90](https://github.com/muhlba91/external-dns-provider-adguard/commit/e970a90dc7f3295138dd9ad7830729b5691be689))
* **deps:** update actions/dependency-review-action action to v5 ([606d265](https://github.com/muhlba91/external-dns-provider-adguard/commit/606d265883a7c2556578bbd062c17facb65c3f14))
* **deps:** update actions/setup-go action to v6.5.0 ([b07111d](https://github.com/muhlba91/external-dns-provider-adguard/commit/b07111d356acf25b396c2c131455ab83390756e9))
* **deps:** update actions/setup-go action to v7 ([c384ec3](https://github.com/muhlba91/external-dns-provider-adguard/commit/c384ec3c395034116601cb7daf2af4a63715a6fd))
* **deps:** update actions/upload-artifact action to v7.0.1 ([b8821ec](https://github.com/muhlba91/external-dns-provider-adguard/commit/b8821ece3e5b14fa8e5320f010f6a9fa265f5d7d))
* **deps:** update dependencies ([32646aa](https://github.com/muhlba91/external-dns-provider-adguard/commit/32646aa5c66f442c63e6f299d88549db0e5ab154))
* **deps:** update docker/login-action action to v4.2.0 ([e48605a](https://github.com/muhlba91/external-dns-provider-adguard/commit/e48605af3181fc0b9eb878c06bc0ee719b0ef169))
* **deps:** update docker/login-action action to v4.3.0 ([0e9682f](https://github.com/muhlba91/external-dns-provider-adguard/commit/0e9682fdfdc87d174586a8431fcc8ca606dd4c10))
* **deps:** update docker/login-action action to v4.4.0 ([d80c62e](https://github.com/muhlba91/external-dns-provider-adguard/commit/d80c62e9d64b5ebb61fe8829cbd24f023b15fcd3))
* **deps:** update docker/login-action action to v4.5.0 ([c3a12ff](https://github.com/muhlba91/external-dns-provider-adguard/commit/c3a12ffb1944f94409c8b5f5272a1ec192654087))
* **deps:** update docker/login-action action to v4.5.1 ([29f9f7e](https://github.com/muhlba91/external-dns-provider-adguard/commit/29f9f7e80de12ba90c6fa72ebbb7873bbff12ea8))
* **deps:** update docker/login-action action to v4.5.2 ([4fd876c](https://github.com/muhlba91/external-dns-provider-adguard/commit/4fd876c628ea88a68c96b3d269373f479880f336))
* **deps:** update docker/login-action action to v4.6.0 ([8496958](https://github.com/muhlba91/external-dns-provider-adguard/commit/849695817cdc7f52b0960b18c490b141d77deaad))
* **deps:** update docker/setup-buildx-action action to v4.1.0 ([6e7d63f](https://github.com/muhlba91/external-dns-provider-adguard/commit/6e7d63f9588f2ad823dfdc0f4e512db3c93d2fa7))
* **deps:** update docker/setup-buildx-action action to v4.2.0 ([aa014b0](https://github.com/muhlba91/external-dns-provider-adguard/commit/aa014b0275876408527648f724880a3448ba288c))
* **deps:** update docker/setup-qemu-action action to v4.1.0 ([50a89ee](https://github.com/muhlba91/external-dns-provider-adguard/commit/50a89ee9719ad019dfc749896832f6604c8812ad))
* **deps:** update docker/setup-qemu-action action to v4.2.0 ([7460847](https://github.com/muhlba91/external-dns-provider-adguard/commit/74608477df913656e0599fe2814cd43c0e768326))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to 1b7b9f0 ([5785805](https://github.com/muhlba91/external-dns-provider-adguard/commit/57858056428de78feda81779bbbcdb15aba43288))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to aef9602 ([cfc3864](https://github.com/muhlba91/external-dns-provider-adguard/commit/cfc3864a4290408d715de863a05d31372a7841ae))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to b7bb25d ([ff14b2e](https://github.com/muhlba91/external-dns-provider-adguard/commit/ff14b2edb5d1bdf9f57cf124f2e4fed35077b09f))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to d093aa3 ([8e793cc](https://github.com/muhlba91/external-dns-provider-adguard/commit/8e793cc946fc8cd68e804c7f49492199c281f211))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to f5b485e ([56a88ba](https://github.com/muhlba91/external-dns-provider-adguard/commit/56a88bac9d85802fc68b049ecafd338c0834483b))
* **deps:** update github/codeql-action action to v4.35.2 ([f45033d](https://github.com/muhlba91/external-dns-provider-adguard/commit/f45033d7b3ade7adbd7c0cca8159961cb6bccf94))
* **deps:** update github/codeql-action action to v4.35.3 ([d1a770b](https://github.com/muhlba91/external-dns-provider-adguard/commit/d1a770b446ba2a2b8c324d2f7300f7af03e811f9))
* **deps:** update github/codeql-action action to v4.35.4 ([dc76998](https://github.com/muhlba91/external-dns-provider-adguard/commit/dc769982045657163a9c4cba8ed349aa36da8d5d))
* **deps:** update github/codeql-action action to v4.35.5 ([2237fff](https://github.com/muhlba91/external-dns-provider-adguard/commit/2237ffff0b80555d4253fbe913354668f7f6bd70))
* **deps:** update github/codeql-action action to v4.36.0 ([ec64f5c](https://github.com/muhlba91/external-dns-provider-adguard/commit/ec64f5c3f8a31ae131a11b73d0896ce797110af2))
* **deps:** update github/codeql-action action to v4.36.1 ([a0b349a](https://github.com/muhlba91/external-dns-provider-adguard/commit/a0b349af92b69d2c7aa9b967ce85b46027913322))
* **deps:** update github/codeql-action action to v4.36.2 ([8fd8603](https://github.com/muhlba91/external-dns-provider-adguard/commit/8fd86030ecc3ba9655aa009f45cac0a3d6256b68))
* **deps:** update github/codeql-action action to v4.36.3 ([cac92a8](https://github.com/muhlba91/external-dns-provider-adguard/commit/cac92a8bb11f0439263860b2f789f0b00de2f3b9))
* **deps:** update github/codeql-action action to v4.37.0 ([656f014](https://github.com/muhlba91/external-dns-provider-adguard/commit/656f014c73f3a591f591a69972870167af1f6bc8))
* **deps:** update github/codeql-action action to v4.37.1 ([869452b](https://github.com/muhlba91/external-dns-provider-adguard/commit/869452b53f0a7dcdefbe56d741b4acfc2b685810))
* **deps:** update github/codeql-action action to v4.37.2 ([ab6827a](https://github.com/muhlba91/external-dns-provider-adguard/commit/ab6827ac440e95c6cde368ebc1cdebdf69e39aab))
* **deps:** update github/codeql-action action to v4.37.3 ([63fc458](https://github.com/muhlba91/external-dns-provider-adguard/commit/63fc458899695bca9aa8d9dd632d746d05151735))
* **deps:** update github/codeql-action action to v4.37.4 ([71ecf65](https://github.com/muhlba91/external-dns-provider-adguard/commit/71ecf652dea3c81a6777d6ad9d7258d7ca194ec0))
* **deps:** update github/codeql-action action to v4.37.5 ([f523a2e](https://github.com/muhlba91/external-dns-provider-adguard/commit/f523a2ee497055b6fe675d9cd93647318bc0d3d4))
* **deps:** update github/codeql-action action to v4.37.6 ([9669692](https://github.com/muhlba91/external-dns-provider-adguard/commit/9669692443830da629db619f0e7d8b60d5d13fa6))
* **deps:** update github/codeql-action action to v4.37.7 ([66a7e41](https://github.com/muhlba91/external-dns-provider-adguard/commit/66a7e41e5247106733d8ca0b684a25e0acc5c4f9))
* **deps:** update golang.org/x/exp digest to 055de63 ([92a65bc](https://github.com/muhlba91/external-dns-provider-adguard/commit/92a65bc79081c696a896388734cbd40d720f40b3))
* **deps:** update golang.org/x/exp digest to 08cc537 ([f5c35d6](https://github.com/muhlba91/external-dns-provider-adguard/commit/f5c35d6271d7386f473ffd5ac68bc7ff108d4d1a))
* **deps:** update golang.org/x/exp digest to 3d80eb7 ([fc0ee89](https://github.com/muhlba91/external-dns-provider-adguard/commit/fc0ee89b10b0ea803156990b0b6f2fd15899c4c4))
* **deps:** update golang.org/x/exp digest to 50dc527 ([976e730](https://github.com/muhlba91/external-dns-provider-adguard/commit/976e73037a29be53ee99563a6f8a89c93be1ef40))
* **deps:** update golang.org/x/exp digest to 746e56f ([82dd42f](https://github.com/muhlba91/external-dns-provider-adguard/commit/82dd42fb19dc09cb2a5f002d23b0d5ec38108b54))
* **deps:** update golang.org/x/exp digest to 74f9aab ([ddacaa3](https://github.com/muhlba91/external-dns-provider-adguard/commit/ddacaa3ea55fc9429a5cf58b24ce9b5a07b7b09f))
* **deps:** update golang.org/x/exp digest to 764159d ([2ba497c](https://github.com/muhlba91/external-dns-provider-adguard/commit/2ba497c79c4d86826735a71ed81d05138ca53af2))
* **deps:** update golang.org/x/exp digest to 9ea1abe ([e460b7a](https://github.com/muhlba91/external-dns-provider-adguard/commit/e460b7a680fc9b331355a35a4f44334edcbdae5e))
* **deps:** update golang.org/x/exp digest to a8b543c ([0f69fe1](https://github.com/muhlba91/external-dns-provider-adguard/commit/0f69fe17b41598949830d94fc99c707d8b6f55c2))
* **deps:** update golang.org/x/exp digest to b88d891 ([095d220](https://github.com/muhlba91/external-dns-provider-adguard/commit/095d220a34bb65125f00d09e15c1db023ef6dc06))
* **deps:** update golang.org/x/exp digest to c1d0aac ([d3c9729](https://github.com/muhlba91/external-dns-provider-adguard/commit/d3c9729c968578024013d96eb2b1208bc3696de7))
* **deps:** update golang.org/x/exp digest to c48552f ([69e5d42](https://github.com/muhlba91/external-dns-provider-adguard/commit/69e5d4251d3a320175c15ed72e7a84a3f7c79020))
* **deps:** update golang.org/x/exp digest to c761662 ([f773e5b](https://github.com/muhlba91/external-dns-provider-adguard/commit/f773e5b7b736476538a3fe23d9e2173a0cb0824d))
* **deps:** update golang.org/x/exp digest to ee035b5 ([43a4878](https://github.com/muhlba91/external-dns-provider-adguard/commit/43a4878ae470430e31d32ee6f6dacacbcc3fd007))
* **deps:** update golangci/golangci-lint-action action to v9.2.1 ([96d1a02](https://github.com/muhlba91/external-dns-provider-adguard/commit/96d1a029c6f5576eba9325f40a3831673fc0d9da))
* **deps:** update golangci/golangci-lint-action action to v9.3.0 ([8203a58](https://github.com/muhlba91/external-dns-provider-adguard/commit/8203a58e7191da97bb551d897d794276acd35124))
* **deps:** update googleapis/release-please-action action to v4.4.1 ([d9ebc6f](https://github.com/muhlba91/external-dns-provider-adguard/commit/d9ebc6f02a163ece6eb7dc702cfa0df2956c7fa0))
* **deps:** update googleapis/release-please-action action to v5 ([c3d8b74](https://github.com/muhlba91/external-dns-provider-adguard/commit/c3d8b747e810576aec335eb7be3ab45c9ba6c057))
* **deps:** update goreleaser/goreleaser-action action to v7.1.0 ([1d2b78a](https://github.com/muhlba91/external-dns-provider-adguard/commit/1d2b78a39fc48a6add291af19047d7977e7773e0))
* **deps:** update goreleaser/goreleaser-action action to v7.2.1 ([a199fc2](https://github.com/muhlba91/external-dns-provider-adguard/commit/a199fc295625ed69900a8e84e3bbe5cca388bb11))
* **deps:** update goreleaser/goreleaser-action action to v7.2.2 ([a339816](https://github.com/muhlba91/external-dns-provider-adguard/commit/a339816aa2cf12484bd87803bf2b4ba925dc76b4))
* **deps:** update goreleaser/goreleaser-action action to v7.2.3 ([0d7a210](https://github.com/muhlba91/external-dns-provider-adguard/commit/0d7a21065b16406bebb65e89ef1429cd59f66412))
* **deps:** update hadolint/hadolint-action action to v3.4.0 ([47be9c3](https://github.com/muhlba91/external-dns-provider-adguard/commit/47be9c38532cbf0316ac8fdfa42d9c10d3888270))
* **deps:** update module github.com/caarlos0/env/v11 to v11.4.1 ([815a416](https://github.com/muhlba91/external-dns-provider-adguard/commit/815a416e8b0fcf9298788fb206cac4005c51004c))
* **deps:** update module github.com/go-chi/chi/v5 to v5.3.0 ([d11b6a8](https://github.com/muhlba91/external-dns-provider-adguard/commit/d11b6a82823a2a1d02bebc51fc6a8dc9a675f45f))
* **deps:** update module github.com/go-chi/chi/v5 to v5.3.1 ([21f7f6c](https://github.com/muhlba91/external-dns-provider-adguard/commit/21f7f6c56e633546908a81f819a64a8db153ed54))
* **deps:** update module github.com/prometheus/client_golang to v1.24.0 ([d6e0bb2](https://github.com/muhlba91/external-dns-provider-adguard/commit/d6e0bb2737d6b551c80600bffa43bd0d9ba4784d))
* **deps:** update module github.com/prometheus/client_golang to v1.24.1 ([77c4cb2](https://github.com/muhlba91/external-dns-provider-adguard/commit/77c4cb2ccb90d221bc09361b326c69551c615575))
* **deps:** update module github.com/sirupsen/logrus to v1.10.0 ([bdf7870](https://github.com/muhlba91/external-dns-provider-adguard/commit/bdf787023b993ab307032efc108a8a87af63e67e))
* **deps:** update ossf/scorecard-action action to v2.4.4 ([2ef9e08](https://github.com/muhlba91/external-dns-provider-adguard/commit/2ef9e0818dac392e48ffcdfd61d9c2a8a3ddba46))
* **deps:** update siderolabs/conform action to v0.1.0-alpha.31 ([a888386](https://github.com/muhlba91/external-dns-provider-adguard/commit/a8883861b906d2210471cc5c545bf7775f340e3d))
* **deps:** update sigstore/cosign-installer action to v4.1.2 ([1b9fedd](https://github.com/muhlba91/external-dns-provider-adguard/commit/1b9fedd5de14298ac807c164cf8d3def4c201aa8))
* **deps:** update step-security/harden-runner action to v2.17.0 ([a3e2e97](https://github.com/muhlba91/external-dns-provider-adguard/commit/a3e2e973b1c5bd49165e40e85cf9af1dc3d96599))
* **deps:** update step-security/harden-runner action to v2.18.0 ([ccead68](https://github.com/muhlba91/external-dns-provider-adguard/commit/ccead68a337f9ed9a0ee651d78a3bd39d671c3e6))
* **deps:** update step-security/harden-runner action to v2.19.0 ([395c40e](https://github.com/muhlba91/external-dns-provider-adguard/commit/395c40e1489065378c404a31c98fe674ed119e09))
* **deps:** update step-security/harden-runner action to v2.19.1 ([fc558dd](https://github.com/muhlba91/external-dns-provider-adguard/commit/fc558ddf3edb516b2322e34a43311aa53c0fcd94))
* **deps:** update step-security/harden-runner action to v2.19.2 ([f80497d](https://github.com/muhlba91/external-dns-provider-adguard/commit/f80497de4ca8ada30dc7b40ec4c42d884cc5c666))
* **deps:** update step-security/harden-runner action to v2.19.3 ([097d116](https://github.com/muhlba91/external-dns-provider-adguard/commit/097d1169b22f8f56e08fe06578862f9f34def711))
* **deps:** update step-security/harden-runner action to v2.19.4 ([0814cf4](https://github.com/muhlba91/external-dns-provider-adguard/commit/0814cf4f8bf02c294599736ec31f86fc9dd9eb4c))
* **deps:** update step-security/harden-runner action to v2.20.0 ([da7b779](https://github.com/muhlba91/external-dns-provider-adguard/commit/da7b77910caf9c519f2803c23b8f25fd9610acc5))
* **deps:** update step-security/harden-runner action to v2.20.1 ([c3bd101](https://github.com/muhlba91/external-dns-provider-adguard/commit/c3bd1016490cf6be16c7d19789bf87de78f6cd5f))
* **deps:** update step-security/harden-runner action to v2.21.0 ([e771a74](https://github.com/muhlba91/external-dns-provider-adguard/commit/e771a74b23069f9ba99cf2743e7ad94442091025))

## [11.1.1](https://github.com/muhlba91/external-dns-provider-adguard/compare/v11.1.0...v11.1.1) (2026-04-06)


### Bug Fixes

* **ci:** fix attestations and create from checksum and digest ([dfbae49](https://github.com/muhlba91/external-dns-provider-adguard/commit/dfbae4926bb5833db8c120f9c5a94f41da1480ec))

## [11.1.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v11.0.2...v11.1.0) (2026-04-06)


### Features

* **ci:** use dockers_v2 for goreleaser ([c2f0037](https://github.com/muhlba91/external-dns-provider-adguard/commit/c2f00375e95832ef46a0a16a9b2a6ed15c210477))
* **deps:** update all dependencies ([6587c6e](https://github.com/muhlba91/external-dns-provider-adguard/commit/6587c6e6a3f4b8f233485a86c6d6be5ccc192890))
* upgrade go version to 1.26.x ([a885101](https://github.com/muhlba91/external-dns-provider-adguard/commit/a8851017dfc559b2118cab3ba04959b1aa04785d))
* use golangci lint as latest ([ebf0869](https://github.com/muhlba91/external-dns-provider-adguard/commit/ebf0869f31b32896270634c5aba2cb00042699cd))


### Bug Fixes

* **ci:** ignore coveralls errors in pipeline ([ffe3183](https://github.com/muhlba91/external-dns-provider-adguard/commit/ffe3183ae012bf1113913b4b29024a84af74617b))
* fix golint errors ([124fa1b](https://github.com/muhlba91/external-dns-provider-adguard/commit/124fa1b2bcd838d80b46790ece1a4419d8aa2f39))


### Miscellaneous Chores

* **deps:** update actions/attest-build-provenance action to v4 ([e8398d1](https://github.com/muhlba91/external-dns-provider-adguard/commit/e8398d1f3961a5ebc13a5f42afe1201678601d6e))
* **deps:** update actions/attest-build-provenance action to v4.1.0 ([a022430](https://github.com/muhlba91/external-dns-provider-adguard/commit/a0224300d5bb73167863ca1869bc9d89afdb00de))
* **deps:** update actions/dependency-review-action action to v4.8.3 ([cc87a3c](https://github.com/muhlba91/external-dns-provider-adguard/commit/cc87a3cafbe460c48f2f5e33b12fc833558cf10c))
* **deps:** update actions/dependency-review-action action to v4.9.0 ([34229fd](https://github.com/muhlba91/external-dns-provider-adguard/commit/34229fd749e098832c2f3a832fe8018a270cf4dc))
* **deps:** update actions/setup-go action to v6.3.0 ([e3d4f53](https://github.com/muhlba91/external-dns-provider-adguard/commit/e3d4f536d2fc761861b9bb026d6da13d001f1684))
* **deps:** update actions/setup-go action to v6.4.0 ([94beeba](https://github.com/muhlba91/external-dns-provider-adguard/commit/94beeba02df704173e948281ba8482d29cf1ee08))
* **deps:** update actions/upload-artifact action to v7 ([7ae6dbd](https://github.com/muhlba91/external-dns-provider-adguard/commit/7ae6dbdf215f1b8c5a681cc87da67dce1e7bcbeb))
* **deps:** update anchore/sbom-action action to v0.23.0 ([4ff953f](https://github.com/muhlba91/external-dns-provider-adguard/commit/4ff953f573c3c0fcaf9bee6e28200ad0b1dbcf26))
* **deps:** update anchore/sbom-action action to v0.23.1 ([3037113](https://github.com/muhlba91/external-dns-provider-adguard/commit/3037113f900d557d1450d6acb10097d5020417a9))
* **deps:** update anchore/sbom-action action to v0.24.0 ([9615406](https://github.com/muhlba91/external-dns-provider-adguard/commit/961540618add2d4eb10490f608138395201bc0db))
* **deps:** update docker/login-action action to v4 ([9d4596a](https://github.com/muhlba91/external-dns-provider-adguard/commit/9d4596a3a295ea5ec7a8152909fedda45755ea8c))
* **deps:** update docker/login-action action to v4.1.0 ([78fecae](https://github.com/muhlba91/external-dns-provider-adguard/commit/78fecae6a8bb48e501c74c0bd5a4a96f0f4bc474))
* **deps:** update docker/setup-buildx-action action to v4 ([56d5257](https://github.com/muhlba91/external-dns-provider-adguard/commit/56d5257b488fdf528ada40cb6fa1dd47282b3c10))
* **deps:** update docker/setup-qemu-action action to v4 ([67b156b](https://github.com/muhlba91/external-dns-provider-adguard/commit/67b156bac41eaa3b7559a6499fb78047149f80f3))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to a932952 ([f859753](https://github.com/muhlba91/external-dns-provider-adguard/commit/f859753b7e24e744d09878778c27ebf2a0010495))
* **deps:** update github/codeql-action action to v4.32.3 ([1b3c323](https://github.com/muhlba91/external-dns-provider-adguard/commit/1b3c323fdd046cac3405f16ab0f00cc4678fc382))
* **deps:** update github/codeql-action action to v4.32.4 ([07bdd10](https://github.com/muhlba91/external-dns-provider-adguard/commit/07bdd104209f9ab636562eea5161aa89f448de36))
* **deps:** update github/codeql-action action to v4.32.5 ([ffaab22](https://github.com/muhlba91/external-dns-provider-adguard/commit/ffaab229e1699e22e303c0510ce95312658451b5))
* **deps:** update github/codeql-action action to v4.32.6 ([3fa91a1](https://github.com/muhlba91/external-dns-provider-adguard/commit/3fa91a15ad63d333f243dce45235ce4ca8bc42e3))
* **deps:** update github/codeql-action action to v4.33.0 ([3b16565](https://github.com/muhlba91/external-dns-provider-adguard/commit/3b16565bc14c0584cf8066acb8eb8bbc410eee18))
* **deps:** update github/codeql-action action to v4.34.0 ([55e6413](https://github.com/muhlba91/external-dns-provider-adguard/commit/55e6413f0328d6441db9606db0084346700ea98a))
* **deps:** update github/codeql-action action to v4.34.1 ([9e388d1](https://github.com/muhlba91/external-dns-provider-adguard/commit/9e388d1c6b0ea9af4355407e6290119cbba58167))
* **deps:** update github/codeql-action action to v4.35.0 ([3359441](https://github.com/muhlba91/external-dns-provider-adguard/commit/33594415cbce9d248f39eade2a97f071c344a7c7))
* **deps:** update github/codeql-action action to v4.35.1 ([41437be](https://github.com/muhlba91/external-dns-provider-adguard/commit/41437be1a98a6df95dad82caa9aab2f5c963e5c4))
* **deps:** update golang.org/x/exp digest to 2735e65 ([6d5cd77](https://github.com/muhlba91/external-dns-provider-adguard/commit/6d5cd77e81c91491162b28a4c04cede01e49d518))
* **deps:** update golang.org/x/exp digest to 2842357 ([2692d6d](https://github.com/muhlba91/external-dns-provider-adguard/commit/2692d6dab9167b1b3c7034d353c3a2dfeb839ff5))
* **deps:** update golang.org/x/exp digest to 3dfff04 ([36be3e7](https://github.com/muhlba91/external-dns-provider-adguard/commit/36be3e7674506aa003e049c5e222bdde507be7f5))
* **deps:** update golang.org/x/exp digest to 7ab1446 ([68876bf](https://github.com/muhlba91/external-dns-provider-adguard/commit/68876bfd5680a9a67cfbb235df82b07cbaa0e0c7))
* **deps:** update golang.org/x/exp digest to 81e46e3 ([da3497a](https://github.com/muhlba91/external-dns-provider-adguard/commit/da3497aab5cbac07601657a60eccfe64023b7887))
* **deps:** update goreleaser/goreleaser-action action to v7 ([a49eb7f](https://github.com/muhlba91/external-dns-provider-adguard/commit/a49eb7fa889982b5c379054ea43072e35d0e3565))
* **deps:** update module github.com/caarlos0/env/v11 to v11.4.0 ([78b0c70](https://github.com/muhlba91/external-dns-provider-adguard/commit/78b0c7032f2b3af9631063cf02e9c2234f0a590f))
* **deps:** update module sigs.k8s.io/external-dns to v0.21.0 ([38713d7](https://github.com/muhlba91/external-dns-provider-adguard/commit/38713d784813a65c6a2ae67965cc3b6824190f4f))
* **deps:** update sigstore/cosign-installer action to v4.1.0 ([525dd37](https://github.com/muhlba91/external-dns-provider-adguard/commit/525dd37928abad9d5b2e1710890b92d1cce1c0fa))
* **deps:** update sigstore/cosign-installer action to v4.1.1 ([72e9d59](https://github.com/muhlba91/external-dns-provider-adguard/commit/72e9d59d0ebf773fd05e566dcd749334082ad1a5))
* **deps:** update step-security/harden-runner action to v2.15.0 ([2c761a9](https://github.com/muhlba91/external-dns-provider-adguard/commit/2c761a97731c17e082fd2094d44868916ec22457))
* **deps:** update step-security/harden-runner action to v2.15.1 ([8bd058d](https://github.com/muhlba91/external-dns-provider-adguard/commit/8bd058d8063e53c86551cb28d15ad8f676afd18b))
* **deps:** update step-security/harden-runner action to v2.16.0 ([83ab548](https://github.com/muhlba91/external-dns-provider-adguard/commit/83ab548c9071a3c4df5b6b8ca02331f7aa5789e1))
* **deps:** update step-security/harden-runner action to v2.16.1 ([88a047f](https://github.com/muhlba91/external-dns-provider-adguard/commit/88a047fe002e69096cde2f1ad1a23bce651b90f2))

## [11.0.2](https://github.com/muhlba91/external-dns-provider-adguard/compare/v11.0.1...v11.0.2) (2026-02-07)


### Miscellaneous Chores

* **deps:** update actions/attest-build-provenance action to v3.1.0 ([7b5e1fc](https://github.com/muhlba91/external-dns-provider-adguard/commit/7b5e1fc6cff90e77312b15e7d2120fcc89c72374))
* **deps:** update actions/attest-build-provenance action to v3.2.0 ([145f98a](https://github.com/muhlba91/external-dns-provider-adguard/commit/145f98a0097b92219b84013e61a1f2e51a110864))
* **deps:** update actions/checkout action to v6.0.2 ([8c200ef](https://github.com/muhlba91/external-dns-provider-adguard/commit/8c200effb50ce08561550b9e538bb3432cfba087))
* **deps:** update actions/checkout digest to de0fac2 ([f9c2920](https://github.com/muhlba91/external-dns-provider-adguard/commit/f9c2920bc0f70c3036a3975880758ef84d120a92))
* **deps:** update actions/setup-go action to v6.2.0 ([6c9f46c](https://github.com/muhlba91/external-dns-provider-adguard/commit/6c9f46c2a79938261ff56b0134cc88ba07096ce2))
* **deps:** update anchore/sbom-action action to v0.21.0 ([c963947](https://github.com/muhlba91/external-dns-provider-adguard/commit/c9639477c44616da4f99a5208d9ae319812f36c0))
* **deps:** update anchore/sbom-action action to v0.21.1 ([e687964](https://github.com/muhlba91/external-dns-provider-adguard/commit/e687964820daa5e451fec9f07ebb8990bfb6a3bc))
* **deps:** update anchore/sbom-action action to v0.22.0 ([d551f30](https://github.com/muhlba91/external-dns-provider-adguard/commit/d551f30fb26c23f5738242ee14b324aefe65b1f0))
* **deps:** update anchore/sbom-action action to v0.22.1 ([9b720a2](https://github.com/muhlba91/external-dns-provider-adguard/commit/9b720a20bc4f06ad9f474074de96c2e7ac4ee211))
* **deps:** update anchore/sbom-action action to v0.22.2 ([7593f80](https://github.com/muhlba91/external-dns-provider-adguard/commit/7593f80cc5572a824a6352ea5a72a4873c54c0bf))
* **deps:** update docker/login-action action to v3.7.0 ([e11d71a](https://github.com/muhlba91/external-dns-provider-adguard/commit/e11d71af2994336df406a97b7d7fb06871ec168b))
* **deps:** update docker/setup-buildx-action action to v3.12.0 ([d6efc3e](https://github.com/muhlba91/external-dns-provider-adguard/commit/d6efc3e28e9f3cd9575facf69b6988610af2999b))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to cba10d7 ([9e437df](https://github.com/muhlba91/external-dns-provider-adguard/commit/9e437df3047de2c93cc2e08dfca66bb387ecba68))
* **deps:** update github/codeql-action action to v4.31.10 ([d51752f](https://github.com/muhlba91/external-dns-provider-adguard/commit/d51752f4c499fbdfd4375405e4a08ee17f7d826c))
* **deps:** update github/codeql-action action to v4.31.11 ([9883d1a](https://github.com/muhlba91/external-dns-provider-adguard/commit/9883d1a30b13dd719f0d88664e0b65c2fc8eac94))
* **deps:** update github/codeql-action action to v4.31.9 ([421483c](https://github.com/muhlba91/external-dns-provider-adguard/commit/421483c24c3e0b575987c7f33234bcf11d6e2a8a))
* **deps:** update github/codeql-action action to v4.32.0 ([dbe057a](https://github.com/muhlba91/external-dns-provider-adguard/commit/dbe057af268bf53906608a7fc7a397078138da15))
* **deps:** update github/codeql-action action to v4.32.1 ([f375a6a](https://github.com/muhlba91/external-dns-provider-adguard/commit/f375a6a82d3fd45c83fcae28ad9b8b8bcde46f01))
* **deps:** update github/codeql-action action to v4.32.2 ([f62fb0c](https://github.com/muhlba91/external-dns-provider-adguard/commit/f62fb0ca75ebfcdc4af28ceef907bb79251b466b))
* **deps:** update golang.org/x/exp digest to 716be56 ([9064657](https://github.com/muhlba91/external-dns-provider-adguard/commit/9064657e4a2ee7851ca6ead094388221b29ecf57))
* **deps:** update golang.org/x/exp digest to 944ab1f ([af33d05](https://github.com/muhlba91/external-dns-provider-adguard/commit/af33d055d06b397d99a84560856e8b8c6a5edb98))
* **deps:** update module github.com/go-chi/chi/v5 to v5.2.4 ([f427787](https://github.com/muhlba91/external-dns-provider-adguard/commit/f427787bc7a85da4640fc1ed951dd4df3263d7d7))
* **deps:** update module github.com/go-chi/chi/v5 to v5.2.5 ([5bd8804](https://github.com/muhlba91/external-dns-provider-adguard/commit/5bd88043dc4224eabc95441c4da89dfcc3c88bd3))
* **deps:** update module github.com/sirupsen/logrus to v1.9.4 ([165a0a9](https://github.com/muhlba91/external-dns-provider-adguard/commit/165a0a97ae6993a41bb16ce7bfb60c7612aef773))
* **deps:** update step-security/harden-runner action to v2.14.1 ([1173f8d](https://github.com/muhlba91/external-dns-provider-adguard/commit/1173f8d29acd2d88f631522a67502235872a2176))
* **deps:** update step-security/harden-runner action to v2.14.2 ([3df8d4d](https://github.com/muhlba91/external-dns-provider-adguard/commit/3df8d4d71add3196f9149bfbc046e12be2f90989))

## [11.0.1](https://github.com/muhlba91/external-dns-provider-adguard/compare/v11.0.0...v11.0.1) (2025-12-13)


### Miscellaneous Chores

* **deps:** update actions/checkout action to v5.0.1 ([bf5592c](https://github.com/muhlba91/external-dns-provider-adguard/commit/bf5592cd870a5b583375b9c7c6fd2547f17781ec))
* **deps:** update actions/checkout action to v6 ([8a200bb](https://github.com/muhlba91/external-dns-provider-adguard/commit/8a200bb9586b0a4d694ac1ab2ff152b48426a755))
* **deps:** update actions/checkout action to v6.0.1 ([4f58012](https://github.com/muhlba91/external-dns-provider-adguard/commit/4f5801224cc2041614ecb5e042e78f8c42e88ada))
* **deps:** update actions/checkout digest to 8e8c483 ([4446971](https://github.com/muhlba91/external-dns-provider-adguard/commit/4446971d6583c4de912260fb081fd87c2c3b40b3))
* **deps:** update actions/checkout digest to 93cb6ef ([bbf291d](https://github.com/muhlba91/external-dns-provider-adguard/commit/bbf291d2f7e50727809ca0d35bedd8987975912b))
* **deps:** update actions/setup-go action to v6.1.0 ([ddd86dd](https://github.com/muhlba91/external-dns-provider-adguard/commit/ddd86dd0c87f239866fda86bda6e4d609d4f7098))
* **deps:** update actions/upload-artifact action to v6 ([712ada9](https://github.com/muhlba91/external-dns-provider-adguard/commit/712ada91f2f8e2272c214cb99d1bd3226418363e))
* **deps:** update anchore/sbom-action action to v0.20.10 ([5cb23e9](https://github.com/muhlba91/external-dns-provider-adguard/commit/5cb23e959cc3155241a3b8f1751f3d2eb63f8f12))
* **deps:** update anchore/sbom-action action to v0.20.11 ([990cd17](https://github.com/muhlba91/external-dns-provider-adguard/commit/990cd17ff80ed24a4ac9bc00a7d2dc1f5845b6a5))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to 2b7c93f ([549c827](https://github.com/muhlba91/external-dns-provider-adguard/commit/549c82728924f764f5ea77d5e6385dd1984147e5))
* **deps:** update github/codeql-action action to v4.31.4 ([3c56547](https://github.com/muhlba91/external-dns-provider-adguard/commit/3c56547273559e82c5acd08a3e88b1a77d88c80f))
* **deps:** update github/codeql-action action to v4.31.5 ([cc9ae19](https://github.com/muhlba91/external-dns-provider-adguard/commit/cc9ae19ecedc895a4f6edd583b0a406c45578952))
* **deps:** update github/codeql-action action to v4.31.6 ([b591b7d](https://github.com/muhlba91/external-dns-provider-adguard/commit/b591b7d54ce188c9ada9ef161540e10ca159a610))
* **deps:** update github/codeql-action action to v4.31.7 ([8a5f848](https://github.com/muhlba91/external-dns-provider-adguard/commit/8a5f848c92961fc28025a32c18cc2eed1f65fbcd))
* **deps:** update github/codeql-action action to v4.31.8 ([5c38bec](https://github.com/muhlba91/external-dns-provider-adguard/commit/5c38bec6a96195b8ee804a99fc553c9b2524cfa2))
* **deps:** update golang.org/x/exp digest to 8475f28 ([4bf7da8](https://github.com/muhlba91/external-dns-provider-adguard/commit/4bf7da8529034abe7f48613259ed4ae5e71ced9b))
* **deps:** update golang.org/x/exp digest to 87e1e73 ([69cb52e](https://github.com/muhlba91/external-dns-provider-adguard/commit/69cb52eb3a0b9b0f4343127621e40cd10b714aa4))
* **deps:** update golangci/golangci-lint-action action to v9.1.0 ([2b1a114](https://github.com/muhlba91/external-dns-provider-adguard/commit/2b1a114667466b34eb79b24130b7e822fa6da447))
* **deps:** update golangci/golangci-lint-action action to v9.2.0 ([7dc50de](https://github.com/muhlba91/external-dns-provider-adguard/commit/7dc50de332529a25ab184ffc02acd94a59e75a07))
* **deps:** update step-security/harden-runner action to v2.13.3 ([236e1c8](https://github.com/muhlba91/external-dns-provider-adguard/commit/236e1c8443bb6ff6da2a8d6a148c929af084c513))
* **deps:** update step-security/harden-runner action to v2.14.0 ([80cef32](https://github.com/muhlba91/external-dns-provider-adguard/commit/80cef329d871b660ca966f8cec84c32c371cbce3))

## [11.0.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v10.0.1...v11.0.0) (2025-11-15)


### ⚠ BREAKING CHANGES

* introduce windows packages

### Features

* reintroduce windows packages ([0df1007](https://github.com/muhlba91/external-dns-provider-adguard/commit/0df1007415b141b1894fceba4f1ea5c391b9ef1f))

## [10.0.1](https://github.com/muhlba91/external-dns-provider-adguard/compare/v10.0.0...v10.0.1) (2025-11-15)


### Bug Fixes

* **ci:** update goreleaser for cosign ([15afd25](https://github.com/muhlba91/external-dns-provider-adguard/commit/15afd25ef761c3154fd0ac6e699e757c8b4fbe65))

## [10.0.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v9.2.0...v10.0.0) (2025-11-15)


### ⚠ BREAKING CHANGES

* remove windows builds and releases

### Features

* remove windows builds ([5eeb3a6](https://github.com/muhlba91/external-dns-provider-adguard/commit/5eeb3a63bb1aae6779e6ab426c13442d9b78d2bf))

## [9.2.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v9.1.0...v9.2.0) (2025-11-15)


### Miscellaneous Chores

* **deps:** update actions/attest-build-provenance action to v3 ([12de4e0](https://github.com/muhlba91/external-dns-provider-adguard/commit/12de4e09012c2609ccc756004732fc5093380f42))
* **deps:** update actions/dependency-review-action action to v4.7.2 ([d5a00bc](https://github.com/muhlba91/external-dns-provider-adguard/commit/d5a00bc90ddf8e9045c9e2482c56b0a90745635c))
* **deps:** update actions/dependency-review-action action to v4.7.3 ([f11ea95](https://github.com/muhlba91/external-dns-provider-adguard/commit/f11ea95deebbaf05e643e0e0278760eae5094477))
* **deps:** update actions/dependency-review-action action to v4.8.0 ([3ec06f1](https://github.com/muhlba91/external-dns-provider-adguard/commit/3ec06f1e300e46f38724a0bb9ffd6c31332a565b))
* **deps:** update actions/dependency-review-action action to v4.8.1 ([cc426bc](https://github.com/muhlba91/external-dns-provider-adguard/commit/cc426bc55d3a9cc98eb4eb116f24d9d7fbcdae06))
* **deps:** update actions/dependency-review-action action to v4.8.2 ([188974a](https://github.com/muhlba91/external-dns-provider-adguard/commit/188974ad3b36d8e7bc4bdff185d2f1182fe41528))
* **deps:** update actions/setup-go action to v6 ([d55479f](https://github.com/muhlba91/external-dns-provider-adguard/commit/d55479f3829babb5b6a8fa7b30513326a05aa290))
* **deps:** update actions/upload-artifact action to v5 ([6102d55](https://github.com/muhlba91/external-dns-provider-adguard/commit/6102d5532ae4141ae9984b7bd28fa09b2baa13ac))
* **deps:** update anchore/sbom-action action to v0.20.6 ([330fb63](https://github.com/muhlba91/external-dns-provider-adguard/commit/330fb6337116ccf70e50e39e6b76e393d5ce65de))
* **deps:** update anchore/sbom-action action to v0.20.7 ([fe5c1ee](https://github.com/muhlba91/external-dns-provider-adguard/commit/fe5c1ee00fd4bcdcfea1646e4c38466d24d41124))
* **deps:** update anchore/sbom-action action to v0.20.8 ([79fc70f](https://github.com/muhlba91/external-dns-provider-adguard/commit/79fc70f607275fd79de4f29d3afac4f7ea9b210b))
* **deps:** update anchore/sbom-action action to v0.20.9 ([e44e505](https://github.com/muhlba91/external-dns-provider-adguard/commit/e44e505674904265fbfbb00d71f09ae57d0e59f4))
* **deps:** update docker/login-action action to v3.6.0 ([d988127](https://github.com/muhlba91/external-dns-provider-adguard/commit/d988127139aad945fa60fd1f3e8dff46b2eabaab))
* **deps:** update docker/setup-qemu-action action to v3.7.0 ([804da64](https://github.com/muhlba91/external-dns-provider-adguard/commit/804da646769499b97fa6b8cbd5285331151222e1))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to a9f88e0 ([b289bad](https://github.com/muhlba91/external-dns-provider-adguard/commit/b289bad46717375f09204b8f84928eca4fb5ca1b))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to e8a4044 ([fac62cf](https://github.com/muhlba91/external-dns-provider-adguard/commit/fac62cfbb308eb9f945d0dbf08e1af0efdc098e4))
* **deps:** update github/codeql-action action to v3.29.10 ([3e15520](https://github.com/muhlba91/external-dns-provider-adguard/commit/3e15520524b7c1960300025e1fd81929329f2bcd))
* **deps:** update github/codeql-action action to v3.29.11 ([90025b3](https://github.com/muhlba91/external-dns-provider-adguard/commit/90025b3957617651745321c5d49901e97093110c))
* **deps:** update github/codeql-action action to v3.30.0 ([0c08c44](https://github.com/muhlba91/external-dns-provider-adguard/commit/0c08c4449a8862ef8ab643b14733bcb19a7d9af2))
* **deps:** update github/codeql-action action to v3.30.1 ([3bf9ac2](https://github.com/muhlba91/external-dns-provider-adguard/commit/3bf9ac2787d6f0af7ef3390c0c53e00dd56e37a7))
* **deps:** update github/codeql-action action to v3.30.2 ([afff70d](https://github.com/muhlba91/external-dns-provider-adguard/commit/afff70d99af92df095d841190e42ec64fe953471))
* **deps:** update github/codeql-action action to v3.30.3 ([d2504ce](https://github.com/muhlba91/external-dns-provider-adguard/commit/d2504ce98c4014db3f79169e61026ab87c059de5))
* **deps:** update github/codeql-action action to v3.30.4 ([e92ee40](https://github.com/muhlba91/external-dns-provider-adguard/commit/e92ee40fd789999db2d35f57d3e45baaeaa1cb05))
* **deps:** update github/codeql-action action to v3.30.5 ([04ea227](https://github.com/muhlba91/external-dns-provider-adguard/commit/04ea22743b99dd1e593574fe2a000de7e373c08b))
* **deps:** update github/codeql-action action to v3.30.6 ([24dd302](https://github.com/muhlba91/external-dns-provider-adguard/commit/24dd30273f944230f017bf2147cab6231e0a0a3b))
* **deps:** update github/codeql-action action to v3.30.7 ([59b9939](https://github.com/muhlba91/external-dns-provider-adguard/commit/59b9939e0942162ef6e8b43e955edde1ebad5ce9))
* **deps:** update github/codeql-action action to v4 ([417b317](https://github.com/muhlba91/external-dns-provider-adguard/commit/417b31775fa179cf0e12892c90d32e4ecad384f0))
* **deps:** update github/codeql-action action to v4.30.8 ([c3cd23a](https://github.com/muhlba91/external-dns-provider-adguard/commit/c3cd23ab1b5e2327bab161960cac2851e2ec449a))
* **deps:** update github/codeql-action action to v4.30.9 ([7f90faa](https://github.com/muhlba91/external-dns-provider-adguard/commit/7f90faa38842e688a60401915147c03af3e8bd11))
* **deps:** update github/codeql-action action to v4.31.0 ([b11366b](https://github.com/muhlba91/external-dns-provider-adguard/commit/b11366bef40fbe38db69d8dbe31a2853bca35e58))
* **deps:** update github/codeql-action action to v4.31.2 ([bf6d574](https://github.com/muhlba91/external-dns-provider-adguard/commit/bf6d574cc81e4079940b175faf809e50111ff312))
* **deps:** update github/codeql-action action to v4.31.3 ([b99dc0c](https://github.com/muhlba91/external-dns-provider-adguard/commit/b99dc0ccde5d4f6401e754993a84c5a8f2dd6ed9))
* **deps:** update golang.org/x/exp digest to 27f1f14 ([eef25d3](https://github.com/muhlba91/external-dns-provider-adguard/commit/eef25d3a4f826ca5ff027fbee0f7ec2f67559f90))
* **deps:** update golang.org/x/exp digest to 8b4c13b ([13b4d21](https://github.com/muhlba91/external-dns-provider-adguard/commit/13b4d21e962042d3e8a0536ebbbe99828250bbe8))
* **deps:** update golang.org/x/exp digest to 90e834f ([f6d3afa](https://github.com/muhlba91/external-dns-provider-adguard/commit/f6d3afa53514dab5e4b91de47f3945a036f0dbeb))
* **deps:** update golang.org/x/exp digest to a4bb9ff ([2caa0cf](https://github.com/muhlba91/external-dns-provider-adguard/commit/2caa0cf7ad1aad85060aae1e66b152fbac845dda))
* **deps:** update golang.org/x/exp digest to d2f985d ([4cb870b](https://github.com/muhlba91/external-dns-provider-adguard/commit/4cb870b67c5db67110d72401e86a9863aec46b2b))
* **deps:** update golang.org/x/exp digest to df92998 ([4963821](https://github.com/muhlba91/external-dns-provider-adguard/commit/4963821ea1aed209074b2ab3d303afa73260d108))
* **deps:** update golang.org/x/exp digest to e25ba8c ([6bbb42d](https://github.com/muhlba91/external-dns-provider-adguard/commit/6bbb42d582f7c0af662d404aa07ba27608d8ed34))
* **deps:** update golangci/golangci-lint-action action to v9 ([d723b3d](https://github.com/muhlba91/external-dns-provider-adguard/commit/d723b3d4e9626de6c6ae452758bb211ca9949721))
* **deps:** update googleapis/release-please-action action to v4.3.0 ([e12eaab](https://github.com/muhlba91/external-dns-provider-adguard/commit/e12eaab70f590eeb1a9a9643b8b1980c079856ee))
* **deps:** update googleapis/release-please-action action to v4.4.0 ([8913fdb](https://github.com/muhlba91/external-dns-provider-adguard/commit/8913fdbe31434f4b2f81e8bbd25648baac375123))
* **deps:** update hadolint/hadolint-action action to v3.2.0 ([300dd4c](https://github.com/muhlba91/external-dns-provider-adguard/commit/300dd4c19a82fdef303c3fc4314123787cedd869))
* **deps:** update hadolint/hadolint-action action to v3.3.0 ([f48a17b](https://github.com/muhlba91/external-dns-provider-adguard/commit/f48a17b915212a187c23a5fea9466229f7bc1bc4))
* **deps:** update module github.com/go-chi/chi/v5 to v5.2.3 ([3ccdf0a](https://github.com/muhlba91/external-dns-provider-adguard/commit/3ccdf0a4bcc7ac8a8eeb12e7ddf8dbe1fd4565c7))
* **deps:** update module github.com/prometheus/client_golang to v1.23.1 ([e1bdc50](https://github.com/muhlba91/external-dns-provider-adguard/commit/e1bdc507b64646e5136f85b10c88e0bf669ef270))
* **deps:** update module github.com/prometheus/client_golang to v1.23.2 ([756b5d5](https://github.com/muhlba91/external-dns-provider-adguard/commit/756b5d52b60dd4c133fca723fb828028806e57f2))
* **deps:** update module github.com/stretchr/testify to v1.11.0 ([2207af7](https://github.com/muhlba91/external-dns-provider-adguard/commit/2207af7c73e76e1207b2359c47b7276ab2f0a86a))
* **deps:** update module github.com/stretchr/testify to v1.11.1 ([464e0b6](https://github.com/muhlba91/external-dns-provider-adguard/commit/464e0b6234f99c6dac1b3b29ea26fd00ee781cd5))
* **deps:** update module sigs.k8s.io/external-dns to v0.19.0 ([4cd8d66](https://github.com/muhlba91/external-dns-provider-adguard/commit/4cd8d667c3bedbef2646011f9b637e8073f32049))
* **deps:** update module sigs.k8s.io/external-dns to v0.20.0 ([9aa68f2](https://github.com/muhlba91/external-dns-provider-adguard/commit/9aa68f2b9eb5b17f200e995076ab825ab34f345d))
* **deps:** update ossf/scorecard-action action to v2.4.3 ([87d653c](https://github.com/muhlba91/external-dns-provider-adguard/commit/87d653c60d9fa90027b194b7480870a09a343413))
* **deps:** update sigstore/cosign-installer action to v3.10.0 ([a5cae23](https://github.com/muhlba91/external-dns-provider-adguard/commit/a5cae2324216646a1c7a0a0ea625a26cbd9c512d))
* **deps:** update sigstore/cosign-installer action to v3.10.1 ([6d5f1ac](https://github.com/muhlba91/external-dns-provider-adguard/commit/6d5f1ac10bfce7931d3e20bbc20f291637102309))
* **deps:** update sigstore/cosign-installer action to v4 ([ff79f62](https://github.com/muhlba91/external-dns-provider-adguard/commit/ff79f62b775aa2d243a7a7131febb29cd09cde75))
* **deps:** update step-security/harden-runner action to v2.13.1 ([e2e291a](https://github.com/muhlba91/external-dns-provider-adguard/commit/e2e291a639de4c116084042576a639b8ab16abcc))
* **deps:** update step-security/harden-runner action to v2.13.2 ([df73498](https://github.com/muhlba91/external-dns-provider-adguard/commit/df7349809006a2ea423edf539ec13151da32cc37))
* release 9.2.0 ([7635f1c](https://github.com/muhlba91/external-dns-provider-adguard/commit/7635f1ce53f092394bda754bc4b0e8a507e27d4b))
* tidz up go mods ([1ddf260](https://github.com/muhlba91/external-dns-provider-adguard/commit/1ddf260e95aa205751e5193a511e36d6468c8ce1))

## [9.1.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v9.0.1...v9.1.0) (2025-08-17)


### Features

* update renovate to use preset ([e125716](https://github.com/muhlba91/external-dns-provider-adguard/commit/e125716a2c4ae2ff7647cb196eff9b6ae710e61a))
* upgrade go to v1.25.x ([22c298a](https://github.com/muhlba91/external-dns-provider-adguard/commit/22c298aa2df5216f9a2e536db2edb444e031e724))


### Miscellaneous Chores

* **config:** migrate config renovate.json ([0631e4d](https://github.com/muhlba91/external-dns-provider-adguard/commit/0631e4df61bb89578d75a0aca42a884d93e07bb8))
* **deps:** update actions/checkout action to v4.3.0 ([41dd43c](https://github.com/muhlba91/external-dns-provider-adguard/commit/41dd43c0c28ed94cd9651a2d0b6a7e785a25137c))
* **deps:** update actions/checkout action to v5 ([6886584](https://github.com/muhlba91/external-dns-provider-adguard/commit/6886584c7e733b3750c2e2211d320063186ba70f))
* **deps:** update actions/checkout digest to 08eba0b ([099c85b](https://github.com/muhlba91/external-dns-provider-adguard/commit/099c85b7e8e3ff351a180bada3044786e12c695d))
* **deps:** update anchore/sbom-action action to v0.20.4 ([bd7428e](https://github.com/muhlba91/external-dns-provider-adguard/commit/bd7428e1f54d4e4ce4340377497d6795d50ce962))
* **deps:** update anchore/sbom-action action to v0.20.5 ([54536e9](https://github.com/muhlba91/external-dns-provider-adguard/commit/54536e98f10d2acf1f2d31aedf5d13d1e3f128b4))
* **deps:** update dependency go to v1.24.6 ([0d9575c](https://github.com/muhlba91/external-dns-provider-adguard/commit/0d9575cebefa028cea3292613144eef6abd3f9e2))
* **deps:** update docker/login-action action to v3.5.0 ([a6244cf](https://github.com/muhlba91/external-dns-provider-adguard/commit/a6244cf58f2aa1971ce2e3e75b0c8ece684bd19a))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to cdf4daa ([ac6ed65](https://github.com/muhlba91/external-dns-provider-adguard/commit/ac6ed65d7f4b3ffb7413e89f8438eba4ae9e9157))
* **deps:** update github/codeql-action action to v3.29.5 ([a9a105f](https://github.com/muhlba91/external-dns-provider-adguard/commit/a9a105f113caf807cdf6914d7c725539ca7596bf))
* **deps:** update github/codeql-action action to v3.29.7 ([cbb7636](https://github.com/muhlba91/external-dns-provider-adguard/commit/cbb7636d9128e6477ee75c13c1fc993f271b80b1))
* **deps:** update github/codeql-action action to v3.29.8 ([fe44aef](https://github.com/muhlba91/external-dns-provider-adguard/commit/fe44aef1f2139b63376283175cc94f9ecd364afd))
* **deps:** update github/codeql-action action to v3.29.9 ([7e0b500](https://github.com/muhlba91/external-dns-provider-adguard/commit/7e0b500145771cbc482e70c3f3a8de80f94dfe5c))
* **deps:** update golang.org/x/exp digest to 42675ad ([e88e449](https://github.com/muhlba91/external-dns-provider-adguard/commit/e88e449ab0c1d674b8f51b2cc3e6b3b4ce710b34))
* **deps:** update golang.org/x/exp digest to 51f8813 ([f0870d1](https://github.com/muhlba91/external-dns-provider-adguard/commit/f0870d19e60b93808c17e7cb8bd30bd69532edd6))
* **deps:** update golang.org/x/exp digest to 542afb5 ([2355ee0](https://github.com/muhlba91/external-dns-provider-adguard/commit/2355ee0663d24508942f9b60c80e6e19cd330e16))
* **deps:** update golang.org/x/exp digest to 645b1fa ([dfb2f7b](https://github.com/muhlba91/external-dns-provider-adguard/commit/dfb2f7b8241aa5087b2ed0f5fda4fa3a123a314a))
* **deps:** update golang.org/x/exp digest to 6ae5c78 ([d86a71d](https://github.com/muhlba91/external-dns-provider-adguard/commit/d86a71d60a4d6c0e65ecc96b999fb61f681cf44a))
* **deps:** update golang.org/x/exp digest to a408d31 ([7e446b0](https://github.com/muhlba91/external-dns-provider-adguard/commit/7e446b00f532b1f33bc1087c5bbffce76816466f))
* **deps:** update goreleaser/goreleaser-action action to v6.4.0 ([a577809](https://github.com/muhlba91/external-dns-provider-adguard/commit/a57780968cabd887470cfe69f17fd4f9969dc019))
* **deps:** update module github.com/prometheus/client_golang to v1.23.0 ([11e3392](https://github.com/muhlba91/external-dns-provider-adguard/commit/11e3392074d6f1820055e9336b53005c4bff6d96))
* **deps:** update sigstore/cosign-installer action to v3.9.2 ([87d8c31](https://github.com/muhlba91/external-dns-provider-adguard/commit/87d8c319976707b85b34ed9a37e19ecb87e5d0fe))
* **deps:** update step-security/harden-runner action to v2.13.0 ([a47d3ab](https://github.com/muhlba91/external-dns-provider-adguard/commit/a47d3ab19245350cba816106f6f0701f443474c7))
* update pre-commit ([e24565c](https://github.com/muhlba91/external-dns-provider-adguard/commit/e24565c150f9fe783fc6be3af406638d293a8493))

## [9.0.1](https://github.com/muhlba91/external-dns-provider-adguard/compare/v9.0.0...v9.0.1) (2025-07-11)


### Bug Fixes

* serve default prometheus metrics; fix [#133](https://github.com/muhlba91/external-dns-provider-adguard/issues/133) ([b2d633c](https://github.com/muhlba91/external-dns-provider-adguard/commit/b2d633cf29744732d77875dfc34db74244f2b942))


### Miscellaneous Chores

* **deps:** update anchore/sbom-action action to v0.20.2 ([4e16473](https://github.com/muhlba91/external-dns-provider-adguard/commit/4e16473fed006ed674b9c9da93cc1dd0c0afd63e))
* **deps:** update dependency go to v1.24.5 ([646621a](https://github.com/muhlba91/external-dns-provider-adguard/commit/646621a701773864ff2c973c6987e5e4f481b3f5))
* **deps:** update github/codeql-action action to v3.29.2 ([625edce](https://github.com/muhlba91/external-dns-provider-adguard/commit/625edcea0e78e91afebf04dfa625e5af4ebd3d3f))
* **deps:** update step-security/harden-runner action to v2.12.2 ([a6fd21d](https://github.com/muhlba91/external-dns-provider-adguard/commit/a6fd21da88fe745426210853c1407d8e8a57583c))

## [9.0.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v8.0.1...v9.0.0) (2025-06-29)


### ⚠ BREAKING CHANGES

* **deps:** external-dns v0.18.0 internal interface changes

### Features

* **deps:** update golangci-lint to v2.1.x; update go to 1.24.x ([2a5eba5](https://github.com/muhlba91/external-dns-provider-adguard/commit/2a5eba583fcae2d225a07c0e4fec01be12530517))
* **deps:** upgrade external-dns to v0.18.0 ([4d935a8](https://github.com/muhlba91/external-dns-provider-adguard/commit/4d935a854d80263559dd7fe726c50ce809e3a7a2))


### Miscellaneous Chores

* **deps:** bump github.com/go-chi/chi/v5 from 5.2.1 to 5.2.2 ([a40d864](https://github.com/muhlba91/external-dns-provider-adguard/commit/a40d864a5a3b3710ea7e96e0e2e1487588a3285f))
* **deps:** bump golang.org/x/net from 0.36.0 to 0.38.0 ([35c314b](https://github.com/muhlba91/external-dns-provider-adguard/commit/35c314b92191ec19f86f593d4af4db76bff9e0d3))
* **deps:** update actions/attest-build-provenance action to v2.3.0 ([e1741ec](https://github.com/muhlba91/external-dns-provider-adguard/commit/e1741eca25aec83e43a810884af0143d1f34ceaf))
* **deps:** update actions/attest-build-provenance action to v2.4.0 ([47bceed](https://github.com/muhlba91/external-dns-provider-adguard/commit/47bceed09f2fd56ddc71a28131cb9c858ff1caca))
* **deps:** update actions/dependency-review-action action to v4.6.0 ([57695f2](https://github.com/muhlba91/external-dns-provider-adguard/commit/57695f27aed369e9ceba9bd46eae8f47b19ba206))
* **deps:** update actions/dependency-review-action action to v4.7.0 ([a482f5e](https://github.com/muhlba91/external-dns-provider-adguard/commit/a482f5e572d1705f9b421f4c080e27656fddf890))
* **deps:** update actions/dependency-review-action action to v4.7.1 ([fee0811](https://github.com/muhlba91/external-dns-provider-adguard/commit/fee08115ecfe68ce3c5034b6bb13c11ca00d060d))
* **deps:** update actions/setup-go action to v5.4.0 ([5ac17ba](https://github.com/muhlba91/external-dns-provider-adguard/commit/5ac17bae2640b53c45feddd4ee3b66fb56eb232d))
* **deps:** update actions/setup-go action to v5.5.0 ([22af7f7](https://github.com/muhlba91/external-dns-provider-adguard/commit/22af7f75eb86b6d5808d5ecc597484cd0407fb65))
* **deps:** update actions/upload-artifact action to v4.6.2 ([ebec999](https://github.com/muhlba91/external-dns-provider-adguard/commit/ebec999d9960f5b4a84f56600a89be6dc4bb2199))
* **deps:** update anchore/sbom-action action to v0.19.0 ([b32cdba](https://github.com/muhlba91/external-dns-provider-adguard/commit/b32cdba28d5edb31276259c819fea2f745736f90))
* **deps:** update anchore/sbom-action action to v0.20.0 ([2c0676f](https://github.com/muhlba91/external-dns-provider-adguard/commit/2c0676f6e48a6bb7d9e262778363c6054cc7d38f))
* **deps:** update anchore/sbom-action action to v0.20.1 ([2faa690](https://github.com/muhlba91/external-dns-provider-adguard/commit/2faa69063cc3baf61bc2a30074e046524516fd21))
* **deps:** update dependency go to v1.24.2 ([faf5d43](https://github.com/muhlba91/external-dns-provider-adguard/commit/faf5d43eb7d89258ed634296f55d2d39f54e3270))
* **deps:** update dependency go to v1.24.3 ([5831c37](https://github.com/muhlba91/external-dns-provider-adguard/commit/5831c3782b5024bce1693ddc789f691e74e1540a))
* **deps:** update dependency go to v1.24.4 ([3f1873a](https://github.com/muhlba91/external-dns-provider-adguard/commit/3f1873ac06d3fcd255576b38f3cbd8bbbe70ef74))
* **deps:** update docker/setup-buildx-action action to v3.11.0 ([53a7ec7](https://github.com/muhlba91/external-dns-provider-adguard/commit/53a7ec723e010d810878138e1fe757d33e926e0b))
* **deps:** update docker/setup-buildx-action action to v3.11.1 ([5f8c6db](https://github.com/muhlba91/external-dns-provider-adguard/commit/5f8c6db369d0fa133899e6199de379c6d4c73e01))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to 188ddfb ([8de20c4](https://github.com/muhlba91/external-dns-provider-adguard/commit/8de20c4a704f58752370e44fc26814dad8e49084))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to 627d6c5 ([2650a00](https://github.com/muhlba91/external-dns-provider-adguard/commit/2650a0020f76d5ddaef8f18a574d8b85dff97b3d))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to c0f429e ([38c77c2](https://github.com/muhlba91/external-dns-provider-adguard/commit/38c77c24425d97844b84cb712ab5e5d6b2eb2c42))
* **deps:** update github/codeql-action action to v3.28.12 ([e86f19b](https://github.com/muhlba91/external-dns-provider-adguard/commit/e86f19b540c0457a4f65627143c88f9f282bcb01))
* **deps:** update github/codeql-action action to v3.28.13 ([a027180](https://github.com/muhlba91/external-dns-provider-adguard/commit/a027180ff02c667eafb2d52dc71d449d50c7a9d6))
* **deps:** update github/codeql-action action to v3.28.14 ([5bc1e89](https://github.com/muhlba91/external-dns-provider-adguard/commit/5bc1e89936274f5fa385ba9ca3677ca5246af0ab))
* **deps:** update github/codeql-action action to v3.28.15 ([fb6fdef](https://github.com/muhlba91/external-dns-provider-adguard/commit/fb6fdef3c331eaacc7500852992750c6ed1405bc))
* **deps:** update github/codeql-action action to v3.28.16 ([7eee990](https://github.com/muhlba91/external-dns-provider-adguard/commit/7eee9900c3b819eff837f3cbb0efb75f37f39090))
* **deps:** update github/codeql-action action to v3.28.17 ([09a64a9](https://github.com/muhlba91/external-dns-provider-adguard/commit/09a64a9947f967e2d32208e94f9db53a017d7f30))
* **deps:** update github/codeql-action action to v3.28.18 ([f315635](https://github.com/muhlba91/external-dns-provider-adguard/commit/f3156352806ca8c368cb6288c26f66cf9700c484))
* **deps:** update github/codeql-action action to v3.28.19 ([315df29](https://github.com/muhlba91/external-dns-provider-adguard/commit/315df293a6b1e10a4b3f25ee1348e07f352b4317))
* **deps:** update github/codeql-action action to v3.29.0 ([e0d637d](https://github.com/muhlba91/external-dns-provider-adguard/commit/e0d637da5f26df861e8a3299eec78bf5c7e7363e))
* **deps:** update github/codeql-action action to v3.29.1 ([d353a4b](https://github.com/muhlba91/external-dns-provider-adguard/commit/d353a4bdfa12d9ead0eb6e65b5f815cb7c6c6272))
* **deps:** update golang.org/x/exp digest to 7e4ce0a ([5d0840a](https://github.com/muhlba91/external-dns-provider-adguard/commit/5d0840afeac4fe24a32b7a9de44131b303df43d4))
* **deps:** update golang.org/x/exp digest to b6e5de4 ([83dafb6](https://github.com/muhlba91/external-dns-provider-adguard/commit/83dafb60a8f3ebf8833dad329137fc55e0911870))
* **deps:** update golang.org/x/exp digest to b7579e2 ([e6a5a7a](https://github.com/muhlba91/external-dns-provider-adguard/commit/e6a5a7a041dd6360c69d4e930eab0bd92cb5c7cb))
* **deps:** update golang.org/x/exp digest to ce4c2cf ([f0b49e1](https://github.com/muhlba91/external-dns-provider-adguard/commit/f0b49e13debd5fd335922bee749477a7e6e9ccf0))
* **deps:** update golang.org/x/exp digest to dcc06ee ([7dfdb40](https://github.com/muhlba91/external-dns-provider-adguard/commit/7dfdb404f591786b3ce54a2439d423927144aa84))
* **deps:** update golangci/golangci-lint-action action to v7 ([186eda8](https://github.com/muhlba91/external-dns-provider-adguard/commit/186eda8f35ba45408688d4aaa52b8a6bc79d60c8))
* **deps:** update golangci/golangci-lint-action action to v7.0.1 ([d589ef1](https://github.com/muhlba91/external-dns-provider-adguard/commit/d589ef15d437334c8d3453485150ed2b196e499e))
* **deps:** update goreleaser/goreleaser-action action to v6.3.0 ([b5a86b1](https://github.com/muhlba91/external-dns-provider-adguard/commit/b5a86b1d956bf97c3c552ed9d3e0ecc7cab4e0ff))
* **deps:** update module sigs.k8s.io/external-dns to v0.17.0 ([4aa7724](https://github.com/muhlba91/external-dns-provider-adguard/commit/4aa77245fdafb59d1bc8f68d19f6b171b1f3d529))
* **deps:** update ossf/scorecard-action action to v2.4.2 ([3e51704](https://github.com/muhlba91/external-dns-provider-adguard/commit/3e5170410f2a23176f17194698cfccf42640d7cb))
* **deps:** update sigstore/cosign-installer action to v3.8.2 ([fb20a8b](https://github.com/muhlba91/external-dns-provider-adguard/commit/fb20a8b8733883c256085d783b7d663a1a66dd4e))
* **deps:** update sigstore/cosign-installer action to v3.9.0 ([12b3bc1](https://github.com/muhlba91/external-dns-provider-adguard/commit/12b3bc1248cc8c3a5239ca6602eafb2ec795fa39))
* **deps:** update sigstore/cosign-installer action to v3.9.1 ([6bf6201](https://github.com/muhlba91/external-dns-provider-adguard/commit/6bf62010e8e4f8f298462ee4dad2772a1394bba4))
* **deps:** update step-security/harden-runner action to v2.11.1 ([d285f2b](https://github.com/muhlba91/external-dns-provider-adguard/commit/d285f2bf1269ec7fb9b5d5c785c18a7fa3f5d259))
* **deps:** update step-security/harden-runner action to v2.12.0 ([6d94caf](https://github.com/muhlba91/external-dns-provider-adguard/commit/6d94caf502a5e68018ad891b0b175a9acc3be1b7))
* **deps:** update step-security/harden-runner action to v2.12.1 ([2836db5](https://github.com/muhlba91/external-dns-provider-adguard/commit/2836db558886ed8a0fdef1573197ae240caa7c3b))
* update golangci to v2 ([cead222](https://github.com/muhlba91/external-dns-provider-adguard/commit/cead2226f3e8c86ff4065d95d8b7dce4371e4936))

## [8.0.1](https://github.com/muhlba91/external-dns-provider-adguard/compare/v8.0.0...v8.0.1) (2025-03-18)


### Miscellaneous Chores

* **ci:** update golangci-lint ([574c130](https://github.com/muhlba91/external-dns-provider-adguard/commit/574c1306ddf65c035604316619f5dff086310549))
* **deps:** update actions/attest-build-provenance action to v1.4.4 ([f09a70c](https://github.com/muhlba91/external-dns-provider-adguard/commit/f09a70c13c823207fb8a7dfc8f8d62fd23e73ea7))
* **deps:** update actions/attest-build-provenance action to v2 ([cbe7073](https://github.com/muhlba91/external-dns-provider-adguard/commit/cbe707300ed59bffdda93ded061c389dc6e58985))
* **deps:** update actions/attest-build-provenance action to v2.0.1 ([33af1ac](https://github.com/muhlba91/external-dns-provider-adguard/commit/33af1ac62b543cbceadd5690cd99e6bb4866e4c7))
* **deps:** update actions/attest-build-provenance action to v2.1.0 ([0e33336](https://github.com/muhlba91/external-dns-provider-adguard/commit/0e33336b0dde99e5d17b42da4cec8a5639567d19))
* **deps:** update actions/attest-build-provenance action to v2.2.0 ([060cd0b](https://github.com/muhlba91/external-dns-provider-adguard/commit/060cd0bce532640d26bc6babe26758c7400aa38b))
* **deps:** update actions/attest-build-provenance action to v2.2.1 ([af0a182](https://github.com/muhlba91/external-dns-provider-adguard/commit/af0a182fc945730df7fb64afb7f85be1593682b0))
* **deps:** update actions/attest-build-provenance action to v2.2.2 ([317a7e1](https://github.com/muhlba91/external-dns-provider-adguard/commit/317a7e1369a424c844ef3cbf931f6b1da743306d))
* **deps:** update actions/attest-build-provenance action to v2.2.3 ([838967a](https://github.com/muhlba91/external-dns-provider-adguard/commit/838967a9919fd4c036cd65e918bc20cf19940f21))
* **deps:** update actions/checkout digest to 11bd719 ([efdcc58](https://github.com/muhlba91/external-dns-provider-adguard/commit/efdcc58be0a39fe523f4c2fa10a80fe4ee581a33))
* **deps:** update actions/checkout digest to eef6144 ([1f7c0a2](https://github.com/muhlba91/external-dns-provider-adguard/commit/1f7c0a26e8d848eec9baf9f2980f51af709e8b40))
* **deps:** update actions/dependency-review-action action to v4.4.0 ([b3acc3e](https://github.com/muhlba91/external-dns-provider-adguard/commit/b3acc3edf83ffb0bca753cb5966e7a43d3e0057f))
* **deps:** update actions/dependency-review-action action to v4.5.0 ([e9f9929](https://github.com/muhlba91/external-dns-provider-adguard/commit/e9f9929891c808027bdbd923fff85473c62948b2))
* **deps:** update actions/setup-go action to v5.2.0 ([ff86090](https://github.com/muhlba91/external-dns-provider-adguard/commit/ff860901717e0c1bafbf6cd599de28e838b32226))
* **deps:** update actions/setup-go action to v5.3.0 ([53aaa24](https://github.com/muhlba91/external-dns-provider-adguard/commit/53aaa242e09ec5d343ec5e1a0d6eaabe6337c883))
* **deps:** update actions/upload-artifact action to v4.5.0 ([5fbaeb8](https://github.com/muhlba91/external-dns-provider-adguard/commit/5fbaeb89be90157557644c872c31620d8cb6a3f0))
* **deps:** update actions/upload-artifact action to v4.6.0 ([063892f](https://github.com/muhlba91/external-dns-provider-adguard/commit/063892f2fd7d67d16bdc9128a6c7e25014fb9aa3))
* **deps:** update actions/upload-artifact action to v4.6.1 ([ffc5042](https://github.com/muhlba91/external-dns-provider-adguard/commit/ffc5042cefc3c15268090b72d2aaa8b73022cfa1))
* **deps:** update anchore/sbom-action action to v0.17.3 ([0944471](https://github.com/muhlba91/external-dns-provider-adguard/commit/094447101dbc570377402838e73411e9f3951d7d))
* **deps:** update anchore/sbom-action action to v0.17.4 ([3bc3ce4](https://github.com/muhlba91/external-dns-provider-adguard/commit/3bc3ce494db8dc3fe057271ca7f2ab7074f1b062))
* **deps:** update anchore/sbom-action action to v0.17.5 ([79417fb](https://github.com/muhlba91/external-dns-provider-adguard/commit/79417fbad8be58c8520b0303bc5cfcebc7c34da6))
* **deps:** update anchore/sbom-action action to v0.17.6 ([35c092c](https://github.com/muhlba91/external-dns-provider-adguard/commit/35c092cd0692acbcac08e3cf2cd8423a428e2867))
* **deps:** update anchore/sbom-action action to v0.17.7 ([821257e](https://github.com/muhlba91/external-dns-provider-adguard/commit/821257e345f4fad516da5d2e34cd0f5b0821b347))
* **deps:** update anchore/sbom-action action to v0.17.8 ([5ebe67f](https://github.com/muhlba91/external-dns-provider-adguard/commit/5ebe67fa8f4d8c7016e665ed34688e18f7095ba3))
* **deps:** update anchore/sbom-action action to v0.17.9 ([6d3640f](https://github.com/muhlba91/external-dns-provider-adguard/commit/6d3640f6496c96d1ee86a3323eb43f669e7554e9))
* **deps:** update anchore/sbom-action action to v0.18.0 ([6bac834](https://github.com/muhlba91/external-dns-provider-adguard/commit/6bac834118ecf4122e52cabe3d7e95d265ee2aa6))
* **deps:** update dependency go to v1.23.3 ([d5b64fc](https://github.com/muhlba91/external-dns-provider-adguard/commit/d5b64fcf3a409a89d09d1124f720979076389bc9))
* **deps:** update dependency go to v1.23.4 ([97008d8](https://github.com/muhlba91/external-dns-provider-adguard/commit/97008d8438370838e64a6ca7574e1d2ba7f7f3c5))
* **deps:** update dependency go to v1.23.5 ([f00ad85](https://github.com/muhlba91/external-dns-provider-adguard/commit/f00ad854d231da1384e90d9497100fbdacb278a6))
* **deps:** update dependency go to v1.23.6 ([8ab9922](https://github.com/muhlba91/external-dns-provider-adguard/commit/8ab99223bbb77bc6b12943adf29220662c70faaa))
* **deps:** update dependency go to v1.24.1 ([3a7844e](https://github.com/muhlba91/external-dns-provider-adguard/commit/3a7844e9926b810de341088f879f65b977a3f646))
* **deps:** update docker/login-action action to v3.4.0 ([45b4e1e](https://github.com/muhlba91/external-dns-provider-adguard/commit/45b4e1e85febe809aa8ff734f42fa6dca7015b33))
* **deps:** update docker/setup-buildx-action action to v3.10.0 ([19dadfb](https://github.com/muhlba91/external-dns-provider-adguard/commit/19dadfbafa32eb31387627fc7b9aeaf3e2b53977))
* **deps:** update docker/setup-buildx-action action to v3.8.0 ([073b12b](https://github.com/muhlba91/external-dns-provider-adguard/commit/073b12b839e5f1207a2ba83eb163e6d4edb19f64))
* **deps:** update docker/setup-buildx-action action to v3.9.0 ([35783d4](https://github.com/muhlba91/external-dns-provider-adguard/commit/35783d494664dcfe1fa5b6173eecbc86757036ec))
* **deps:** update docker/setup-qemu-action action to v3.3.0 ([677cc09](https://github.com/muhlba91/external-dns-provider-adguard/commit/677cc09ac75d1d718acd4f13d297f4fa61e3fa4a))
* **deps:** update docker/setup-qemu-action action to v3.4.0 ([0e3086b](https://github.com/muhlba91/external-dns-provider-adguard/commit/0e3086bfa697202fb9bb878fa2915744ff671a34))
* **deps:** update docker/setup-qemu-action action to v3.5.0 ([8ae36a6](https://github.com/muhlba91/external-dns-provider-adguard/commit/8ae36a6d7a1f1cd58a738f01e57bc01e43b3b90f))
* **deps:** update docker/setup-qemu-action action to v3.6.0 ([f255cc4](https://github.com/muhlba91/external-dns-provider-adguard/commit/f255cc4b8ae2dc3d7be90b627ef684b32f807675))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to 6cd937e ([35a49e3](https://github.com/muhlba91/external-dns-provider-adguard/commit/35a49e322d6d5bbe8e460149b5c53a5ff6f80a69))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to 6ec5aa9 ([027f482](https://github.com/muhlba91/external-dns-provider-adguard/commit/027f4828def9b9c6a11b01ee7297cc3beb82eb00))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to b35229a ([75dc2cc](https://github.com/muhlba91/external-dns-provider-adguard/commit/75dc2cc8406863decceafcb02d1df37bb0df645a))
* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to d71f4b2 ([f992801](https://github.com/muhlba91/external-dns-provider-adguard/commit/f992801909da5300d3644f55b414aa5d977325b0))
* **deps:** update github/codeql-action action to v3.27.1 ([bf2855b](https://github.com/muhlba91/external-dns-provider-adguard/commit/bf2855b9130ab2f8efa49f1567d54d3a850e24cc))
* **deps:** update github/codeql-action action to v3.27.2 ([51f9776](https://github.com/muhlba91/external-dns-provider-adguard/commit/51f977680dc94ca5e67a23ae27e40186a31483ce))
* **deps:** update github/codeql-action action to v3.27.3 ([f7059ac](https://github.com/muhlba91/external-dns-provider-adguard/commit/f7059ac3248cfd83227732cb4b6c2c0fd87a9f3e))
* **deps:** update github/codeql-action action to v3.27.4 ([b7421b6](https://github.com/muhlba91/external-dns-provider-adguard/commit/b7421b62d7666ac7d4e77b876595c87908c55ebe))
* **deps:** update github/codeql-action action to v3.27.5 ([77b5494](https://github.com/muhlba91/external-dns-provider-adguard/commit/77b54941543671aa831e01325b8b74b49648aad2))
* **deps:** update github/codeql-action action to v3.27.6 ([fb66874](https://github.com/muhlba91/external-dns-provider-adguard/commit/fb66874737767f80f1e5e9b6b01af9c944147ade))
* **deps:** update github/codeql-action action to v3.27.7 ([cf70be6](https://github.com/muhlba91/external-dns-provider-adguard/commit/cf70be6d3e99c4c17f25bab7e1f50ab423e640e6))
* **deps:** update github/codeql-action action to v3.27.8 ([50bd52e](https://github.com/muhlba91/external-dns-provider-adguard/commit/50bd52e47e3eacfe2fb580a7a3c5d02f91b0fe74))
* **deps:** update github/codeql-action action to v3.27.9 ([691db20](https://github.com/muhlba91/external-dns-provider-adguard/commit/691db2077cb58c0544a52f4ea5dddec4bec75ed2))
* **deps:** update github/codeql-action action to v3.28.0 ([c68c9ba](https://github.com/muhlba91/external-dns-provider-adguard/commit/c68c9bab12ef3c5295e42e5aed3b5f6ed3a4574e))
* **deps:** update github/codeql-action action to v3.28.1 ([190b428](https://github.com/muhlba91/external-dns-provider-adguard/commit/190b428226920fd1826111331c37bf0b0979f270))
* **deps:** update github/codeql-action action to v3.28.10 ([a2b56f1](https://github.com/muhlba91/external-dns-provider-adguard/commit/a2b56f154b34c1c3640d44d052ea9ceb364a2386))
* **deps:** update github/codeql-action action to v3.28.11 ([7b841f1](https://github.com/muhlba91/external-dns-provider-adguard/commit/7b841f13c1452d5443823afd7e8a07ebb59aac61))
* **deps:** update github/codeql-action action to v3.28.2 ([b53f707](https://github.com/muhlba91/external-dns-provider-adguard/commit/b53f707d54cc6e7c05733136052d83cd60a610cc))
* **deps:** update github/codeql-action action to v3.28.3 ([d3b70d9](https://github.com/muhlba91/external-dns-provider-adguard/commit/d3b70d9c39296df1afef9ce7906861cb7c1966c9))
* **deps:** update github/codeql-action action to v3.28.4 ([3a3cf4c](https://github.com/muhlba91/external-dns-provider-adguard/commit/3a3cf4cb695be9c41f297919b76acfe5070fb834))
* **deps:** update github/codeql-action action to v3.28.5 ([362c1ca](https://github.com/muhlba91/external-dns-provider-adguard/commit/362c1ca7337a77f1d7e30c52ca678b57ae3207bf))
* **deps:** update github/codeql-action action to v3.28.6 ([b245e8e](https://github.com/muhlba91/external-dns-provider-adguard/commit/b245e8e3bc00ad7f550bf2a76df362b1289544a3))
* **deps:** update github/codeql-action action to v3.28.7 ([7ec8ffa](https://github.com/muhlba91/external-dns-provider-adguard/commit/7ec8ffa8e55b597f6f2faa305ae411e03131a4a5))
* **deps:** update github/codeql-action action to v3.28.8 ([196c104](https://github.com/muhlba91/external-dns-provider-adguard/commit/196c104b41098c255749d7d1a03ede60b5693d12))
* **deps:** update github/codeql-action action to v3.28.9 ([bddcf3b](https://github.com/muhlba91/external-dns-provider-adguard/commit/bddcf3b4f0980278f163157a1ccb840c08cfaf76))
* **deps:** update golang.org/x/exp digest to 054e65f ([87b383d](https://github.com/muhlba91/external-dns-provider-adguard/commit/87b383d5b3e74f48c7662ceaf7faab83b9808f59))
* **deps:** update golang.org/x/exp digest to 1443442 ([b1d95bf](https://github.com/muhlba91/external-dns-provider-adguard/commit/b1d95bfc511fb451d74c8617a75125f3657c7219))
* **deps:** update golang.org/x/exp digest to 1829a12 ([cf30c1e](https://github.com/muhlba91/external-dns-provider-adguard/commit/cf30c1ec205b85c6faef1a35f840629b0473086d))
* **deps:** update golang.org/x/exp digest to 225e2ab ([1b0b8f4](https://github.com/muhlba91/external-dns-provider-adguard/commit/1b0b8f40618438a77ba1c50597c42f79dd6524e7))
* **deps:** update golang.org/x/exp digest to 2d47ceb ([26d99c7](https://github.com/muhlba91/external-dns-provider-adguard/commit/26d99c77e14c61206c149c280b72625a07984604))
* **deps:** update golang.org/x/exp digest to 3edf0e9 ([71876b9](https://github.com/muhlba91/external-dns-provider-adguard/commit/71876b9fb45fb441030908e4c5829dacd178b998))
* **deps:** update golang.org/x/exp digest to 43b7b7c ([dd0f34a](https://github.com/muhlba91/external-dns-provider-adguard/commit/dd0f34ae3da5d29c5200dce7ec12bfe424459745))
* **deps:** update golang.org/x/exp digest to 4a55095 ([69197a5](https://github.com/muhlba91/external-dns-provider-adguard/commit/69197a5c245d08d4957baf701936bd646a03b8d6))
* **deps:** update golang.org/x/exp digest to 7588d65 ([be0678f](https://github.com/muhlba91/external-dns-provider-adguard/commit/be0678fbd2e9c1460f3321603009adc73799aa74))
* **deps:** update golang.org/x/exp digest to 7d7fa50 ([602c9d4](https://github.com/muhlba91/external-dns-provider-adguard/commit/602c9d4a800af7db3f307e76959423aea101c0ce))
* **deps:** update golang.org/x/exp digest to 939b2ce ([b42f58b](https://github.com/muhlba91/external-dns-provider-adguard/commit/b42f58bd8d9a8b6085693fef61c7218fbf2b08f0))
* **deps:** update golang.org/x/exp digest to aa4b98e ([6517506](https://github.com/muhlba91/external-dns-provider-adguard/commit/6517506462a040caefa54121991ff48c51ffe110))
* **deps:** update golang.org/x/exp digest to b2144cd ([0cce365](https://github.com/muhlba91/external-dns-provider-adguard/commit/0cce36581ced2b8469fd991bd36ab0fbadadbc62))
* **deps:** update golang.org/x/exp digest to dead583 ([fefffa9](https://github.com/muhlba91/external-dns-provider-adguard/commit/fefffa9df1d67887ed76bc3061cc290916ed3de9))
* **deps:** update golang.org/x/exp digest to e0ece0d ([d748a6e](https://github.com/muhlba91/external-dns-provider-adguard/commit/d748a6e47fb4d55551165a427aadad4515f51c67))
* **deps:** update golang.org/x/exp digest to eff6e97 ([6dffbb4](https://github.com/muhlba91/external-dns-provider-adguard/commit/6dffbb49b1031c1e7dafb736a0bd282135583e48))
* **deps:** update golang.org/x/exp digest to f66d83c ([575ebb3](https://github.com/muhlba91/external-dns-provider-adguard/commit/575ebb3c6338dc4a7995badbf3d19bfda06ad561))
* **deps:** update golang.org/x/exp digest to f9890c6 ([8b1c086](https://github.com/muhlba91/external-dns-provider-adguard/commit/8b1c086ba91c205ad362d8db007a0eeb658c66fb))
* **deps:** update golangci/golangci-lint-action action to v6.2.0 ([431830d](https://github.com/muhlba91/external-dns-provider-adguard/commit/431830d921fef48d72ee8857447bdd07855d00e2))
* **deps:** update golangci/golangci-lint-action action to v6.3.0 ([a690ac5](https://github.com/muhlba91/external-dns-provider-adguard/commit/a690ac5ee44d229928a04227f51de216a6003cf3))
* **deps:** update golangci/golangci-lint-action action to v6.3.1 ([0e76099](https://github.com/muhlba91/external-dns-provider-adguard/commit/0e76099e31232575beb5f43a36033a3e6ec614d3))
* **deps:** update golangci/golangci-lint-action action to v6.3.2 ([1ed626b](https://github.com/muhlba91/external-dns-provider-adguard/commit/1ed626be5e2ec7abe4f5955962b2f47de6edba13))
* **deps:** update golangci/golangci-lint-action action to v6.3.3 ([910f75d](https://github.com/muhlba91/external-dns-provider-adguard/commit/910f75db861e60a2a8bcf89f9b980f37b4f9d791))
* **deps:** update golangci/golangci-lint-action action to v6.4.0 ([63d4443](https://github.com/muhlba91/external-dns-provider-adguard/commit/63d4443f3aa73533754b36e5cae18e2fc67502cd))
* **deps:** update golangci/golangci-lint-action action to v6.4.1 ([a54a3cc](https://github.com/muhlba91/external-dns-provider-adguard/commit/a54a3cc2bf704dc878c6000c62696623648f9569))
* **deps:** update golangci/golangci-lint-action action to v6.5.0 ([c2a6051](https://github.com/muhlba91/external-dns-provider-adguard/commit/c2a6051bb8b65098431f72b3b591322a9704e52b))
* **deps:** update golangci/golangci-lint-action action to v6.5.1 ([e4c311e](https://github.com/muhlba91/external-dns-provider-adguard/commit/e4c311e2f5f60de0761321fe9b7fe8d1d1475e18))
* **deps:** update golangci/golangci-lint-action action to v6.5.2 ([2ac8357](https://github.com/muhlba91/external-dns-provider-adguard/commit/2ac835756360d96b252f7d07d839bf1828f5397a))
* **deps:** update googleapis/release-please-action action to v4.1.4 ([75765b9](https://github.com/muhlba91/external-dns-provider-adguard/commit/75765b9dee8ed699b1af7285e77264b1a0d95db2))
* **deps:** update googleapis/release-please-action action to v4.1.5 ([67bf899](https://github.com/muhlba91/external-dns-provider-adguard/commit/67bf8991bd4afe058962bc40847499aa9bb65b2d))
* **deps:** update googleapis/release-please-action action to v4.2.0 ([4d4b914](https://github.com/muhlba91/external-dns-provider-adguard/commit/4d4b91400328acea4b32ef6e5588113e93463186))
* **deps:** update goreleaser/goreleaser-action action to v6.1.0 ([3cc3da8](https://github.com/muhlba91/external-dns-provider-adguard/commit/3cc3da812ed40309a91f6d1217d63a8fffe8d700))
* **deps:** update goreleaser/goreleaser-action action to v6.2.1 ([6842817](https://github.com/muhlba91/external-dns-provider-adguard/commit/684281779b1ce354eca5b780cafbd147e2a736fd))
* **deps:** update module github.com/caarlos0/env/v11 to v11.3.0 ([54e896a](https://github.com/muhlba91/external-dns-provider-adguard/commit/54e896af9d6f182afb5d6836bbe678e7ec7be274))
* **deps:** update module github.com/caarlos0/env/v11 to v11.3.1 ([1298185](https://github.com/muhlba91/external-dns-provider-adguard/commit/1298185a51b23d544c93483dcc248e5d1f47485d))
* **deps:** update module github.com/go-chi/chi/v5 to v5.2.0 ([a8d4338](https://github.com/muhlba91/external-dns-provider-adguard/commit/a8d43386bff079141a8876165ad3528d58769099))
* **deps:** update module github.com/go-chi/chi/v5 to v5.2.1 ([20e1bb3](https://github.com/muhlba91/external-dns-provider-adguard/commit/20e1bb305984c1e94d986cd3d5966f1c9d4b5799))
* **deps:** update module github.com/stretchr/testify to v1.10.0 ([b6df06a](https://github.com/muhlba91/external-dns-provider-adguard/commit/b6df06af87d984fae43ea0242e35c59f19c221db))
* **deps:** update module sigs.k8s.io/external-dns to v0.15.1 ([9020318](https://github.com/muhlba91/external-dns-provider-adguard/commit/902031862769d4b78f87d4d79cef89fe393059e4))
* **deps:** update module sigs.k8s.io/external-dns to v0.16.0 ([ad24992](https://github.com/muhlba91/external-dns-provider-adguard/commit/ad249922f54a1419ee0f7a19bd430ee87c98e2ed))
* **deps:** update module sigs.k8s.io/external-dns to v0.16.1 ([c94a78e](https://github.com/muhlba91/external-dns-provider-adguard/commit/c94a78e2408efc8c6d6b4279e9c9e69cbb3450d8))
* **deps:** update ossf/scorecard-action action to v2.4.1 ([1c4da04](https://github.com/muhlba91/external-dns-provider-adguard/commit/1c4da0408e2b696b719e67822b4753f43df20107))
* **deps:** update sigstore/cosign-installer action to v3.7.0 ([736b603](https://github.com/muhlba91/external-dns-provider-adguard/commit/736b603802a63689e67e38bf04c73724b0958332))
* **deps:** update sigstore/cosign-installer action to v3.8.0 ([67e054a](https://github.com/muhlba91/external-dns-provider-adguard/commit/67e054ab05e9194f1b0b43eecd4fa6a82383ae7d))
* **deps:** update sigstore/cosign-installer action to v3.8.1 ([ea0d9c1](https://github.com/muhlba91/external-dns-provider-adguard/commit/ea0d9c114937b261a30d4a6bd013eece52cd8287))
* **deps:** update step-security/harden-runner action to v2.10.2 ([021afba](https://github.com/muhlba91/external-dns-provider-adguard/commit/021afba66ea05bc379a3a4e02a3722c4392bdd75))
* **deps:** update step-security/harden-runner action to v2.10.3 ([30216c5](https://github.com/muhlba91/external-dns-provider-adguard/commit/30216c5c71e7fefca887a302ba8f9b65ba528b9d))
* **deps:** update step-security/harden-runner action to v2.10.4 ([286ec37](https://github.com/muhlba91/external-dns-provider-adguard/commit/286ec376723223250c97e590451a90d59d7cf2bb))
* **deps:** update step-security/harden-runner action to v2.11.0 ([fe96b2b](https://github.com/muhlba91/external-dns-provider-adguard/commit/fe96b2bdfc7454c4d449457674152df6852b9cb6))
* introduce repository and project security scanning ([3c87485](https://github.com/muhlba91/external-dns-provider-adguard/commit/3c87485282f8e5d37f0145a1bb3402105a4f83be))

## [8.0.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v7.0.1...v8.0.0) (2024-10-04)


### ⚠ BREAKING CHANGES

* introduce new address and port configuration for healthz endpoint

### Features

* add metrics endpoint ([96e120f](https://github.com/muhlba91/external-dns-provider-adguard/commit/96e120f1e916e2a1ce534fa4bcaa584f48a5204a))
* expose healthz endpoint on different port; collect status from adguard; fix [#131](https://github.com/muhlba91/external-dns-provider-adguard/issues/131) ([bb4678f](https://github.com/muhlba91/external-dns-provider-adguard/commit/bb4678f5af2712233ab454fc88ba54d7a2f84b78))


### Bug Fixes

* add test case for metrics endpoint ([3e8a157](https://github.com/muhlba91/external-dns-provider-adguard/commit/3e8a157b82554d8aff638059049e7d72b6e46984))


### Miscellaneous Chores

* **deps:** update dependency go to v1.23.2 ([a4adb43](https://github.com/muhlba91/external-dns-provider-adguard/commit/a4adb43b96fbd4392fe1e071f1d12aca2ed78829))

## [7.0.1](https://github.com/muhlba91/external-dns-provider-adguard/compare/v7.0.0...v7.0.1) (2024-09-18)


### Bug Fixes

* **ci:** fix goreleaser deprecations ([3b102aa](https://github.com/muhlba91/external-dns-provider-adguard/commit/3b102aa512d2e50074bcd8bc0aca0052de87d298))
* fix parsing TXT owner records; fix [#126](https://github.com/muhlba91/external-dns-provider-adguard/issues/126) ([46e8923](https://github.com/muhlba91/external-dns-provider-adguard/commit/46e8923664772fe494334beddd473c467f2b6e6d))


### Miscellaneous Chores

* **deps:** update dependencies ([c2a4849](https://github.com/muhlba91/external-dns-provider-adguard/commit/c2a484938681b97eb34a6e11ae78114c489cba10))
* **deps:** update golang.org/x/exp digest to 701f63a ([3b2c150](https://github.com/muhlba91/external-dns-provider-adguard/commit/3b2c15081ae0422636c60dd2301f20c1d415e08e))
* **deps:** upgrade env to v11 ([7596a79](https://github.com/muhlba91/external-dns-provider-adguard/commit/7596a79208b0bb9f90168f3553ce3fb1a18eead9))

## [7.0.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v6.0.0...v7.0.0) (2024-09-06)


### Features

* update external-dns to 0.15.0 ([97b5cde](https://github.com/muhlba91/external-dns-provider-adguard/commit/97b5cdef9ced4da4f2fca41b1f24c1bd895c6366))


### Miscellaneous Chores

* **deps:** update all dependencies ([3c92244](https://github.com/muhlba91/external-dns-provider-adguard/commit/3c922447bf51720d2d6f1e87deb3a391beccc57f))
* **deps:** update anchore/sbom-action action to v0.17.1 ([1eac1a7](https://github.com/muhlba91/external-dns-provider-adguard/commit/1eac1a79b1f064bb5a78d33bd72375a235315dee))
* **deps:** update anchore/sbom-action action to v0.17.2 ([e0a75b2](https://github.com/muhlba91/external-dns-provider-adguard/commit/e0a75b214e6c7b24bd2ae96cbc1adff74b0d8f7f))
* **deps:** update golang.org/x/exp digest to 9b4947d ([bc786fb](https://github.com/muhlba91/external-dns-provider-adguard/commit/bc786fbf2fa73857f5cd11b5d3fae87bd0f71f1a))
* **deps:** update golang.org/x/exp digest to e7e105d ([4ae1ae3](https://github.com/muhlba91/external-dns-provider-adguard/commit/4ae1ae34bbf6ad5c2c2a657a1b4f174427d16019))
* **deps:** update to go 1.24.x ([3ceea1c](https://github.com/muhlba91/external-dns-provider-adguard/commit/3ceea1c0c7f91bf51c640fff1040f330b3f1693b))
* release 7.0.0 ([8a6832a](https://github.com/muhlba91/external-dns-provider-adguard/commit/8a6832a1f740846da1fb40bc763264c32b6425b2))

## [6.0.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v5.1.2...v6.0.0) (2024-08-09)


### ⚠ BREAKING CHANGES

* add the important flag by default (ADGUARD_SET_IMPORTANT_FLAG = true)

### Features

* add the important flag to entries; related to [#118](https://github.com/muhlba91/external-dns-provider-adguard/issues/118) ([5a9ab31](https://github.com/muhlba91/external-dns-provider-adguard/commit/5a9ab31a2eac8697e9f3b9bf5429cd3c6611bba8))


### Miscellaneous Chores

* **ci:** move attestations to stable ([222c4e1](https://github.com/muhlba91/external-dns-provider-adguard/commit/222c4e1129e7440ff840e812a93a46b3956337be))
* **deps:** update golang.org/x/exp digest to 0cdaa3a ([e1cc63a](https://github.com/muhlba91/external-dns-provider-adguard/commit/e1cc63a0117f1fc123889ed6a57c20679b93d613))

## [5.1.2](https://github.com/muhlba91/external-dns-provider-adguard/compare/v5.1.1...v5.1.2) (2024-08-08)


### Bug Fixes

* **ci:** fix permissions ([67c4273](https://github.com/muhlba91/external-dns-provider-adguard/commit/67c42735250db6358484b9bb091d719064c69ede))

## [5.1.1](https://github.com/muhlba91/external-dns-provider-adguard/compare/v5.1.0...v5.1.1) (2024-08-08)


### Miscellaneous Chores

* **ci:** add attestations ([22fa1ff](https://github.com/muhlba91/external-dns-provider-adguard/commit/22fa1ff171a6a8ee4e1ab722f5c0f0d2d9203ab8))
* **ci:** add attestations for binaries ([e501710](https://github.com/muhlba91/external-dns-provider-adguard/commit/e501710b26612102e63073a579bf584f4dd333f4))
* **ci:** add permissions for attestations ([134aee0](https://github.com/muhlba91/external-dns-provider-adguard/commit/134aee07730650262b14df773251d9240f993cfd))
* **deps:** update actions/checkout digest to 692973e ([523c2fa](https://github.com/muhlba91/external-dns-provider-adguard/commit/523c2fa247d717416f143abf880f5f54c9b3a7a1))
* **deps:** update anchore/sbom-action action to v0.16.1 ([c2c3275](https://github.com/muhlba91/external-dns-provider-adguard/commit/c2c327545bbac063b299c0958cb3371f364e1f93))
* **deps:** update anchore/sbom-action action to v0.17.0 ([e9be1e7](https://github.com/muhlba91/external-dns-provider-adguard/commit/e9be1e746f28b39aa70fbc14d3041b0ca1f53a0e))
* **deps:** update dependencies ([f8b2bfb](https://github.com/muhlba91/external-dns-provider-adguard/commit/f8b2bfbb5dd7de07903f8eb7c4c5e25288482e68))
* **deps:** update dependency go to v1.22.5 ([83e87f0](https://github.com/muhlba91/external-dns-provider-adguard/commit/83e87f0c85e059a96b8dea917869913813e68cbf))
* **deps:** update dependency go to v1.22.6 ([894eb2a](https://github.com/muhlba91/external-dns-provider-adguard/commit/894eb2aec22219b4e8b419ce5f85b389c0df8b2d))
* **deps:** update golang.org/x/exp digest to 46b0784 ([3b45763](https://github.com/muhlba91/external-dns-provider-adguard/commit/3b45763b685110535ec5cf10fede72af2e21c867))
* **deps:** update golang.org/x/exp digest to 7f521ea ([2301d99](https://github.com/muhlba91/external-dns-provider-adguard/commit/2301d999cd0f31cc5514a8f533ca5bc0c960ce80))
* **deps:** update golang.org/x/exp digest to 8a7402a ([bfc898e](https://github.com/muhlba91/external-dns-provider-adguard/commit/bfc898ee27a1e0205d24d8d0e9588547a633bf93))
* **deps:** update golang.org/x/exp digest to e3f2596 ([a33eeca](https://github.com/muhlba91/external-dns-provider-adguard/commit/a33eeca7094b2303bbecbd154d37c478a821f31d))
* **deps:** update module github.com/go-chi/chi/v5 to v5.0.13 ([932b275](https://github.com/muhlba91/external-dns-provider-adguard/commit/932b27525415cb39683b6718fc98556349d4af17))
* **deps:** update module github.com/go-chi/chi/v5 to v5.0.14 ([8cb84ad](https://github.com/muhlba91/external-dns-provider-adguard/commit/8cb84ade7587eda776c704830a01278dacd2e8ef))
* **deps:** update module github.com/go-chi/chi/v5 to v5.1.0 ([edd8b68](https://github.com/muhlba91/external-dns-provider-adguard/commit/edd8b680185e7126470d6204120ec5dda85ba5b1))
* **deps:** update sigstore/cosign-installer action to v3.6.0 ([6bec41b](https://github.com/muhlba91/external-dns-provider-adguard/commit/6bec41b0c9881d2da54acaddb95337fb8ac76bd6))

## [5.1.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v5.0.1...v5.1.0) (2024-06-11)


### Bug Fixes

* cleanup go modules ([37d51da](https://github.com/muhlba91/external-dns-provider-adguard/commit/37d51daf262631d9c95e53de220f63e1edabdd27))
* fix goreleaser update to v2 ([8780139](https://github.com/muhlba91/external-dns-provider-adguard/commit/878013934823437bad615dfb4b69eab7bf2d19dd))


### Miscellaneous Chores

* **deps:** update actions/checkout digest to 0ad4b8f ([9533e65](https://github.com/muhlba91/external-dns-provider-adguard/commit/9533e650041ea8aac85fb476a7c1f9357887ca5b))
* **deps:** update actions/checkout digest to 0ad4b8f ([185e6b6](https://github.com/muhlba91/external-dns-provider-adguard/commit/185e6b60f66447c88aa37de9053b16898e6e5635))
* **deps:** update actions/checkout digest to 1d96c77 ([9bea625](https://github.com/muhlba91/external-dns-provider-adguard/commit/9bea6255454dafd383ebbe322088bf487670b1e2))
* **deps:** update actions/checkout digest to 44c2b7a ([c202512](https://github.com/muhlba91/external-dns-provider-adguard/commit/c2025125ad20fa2b7302ff82f9526b989cf18d29))
* **deps:** update actions/checkout digest to a5ac7e5 ([defc7ea](https://github.com/muhlba91/external-dns-provider-adguard/commit/defc7ea58d47e09470a48dca1dd8f93ca7a18fa4))
* **deps:** update anchore/sbom-action action to v0.15.11 ([edd07b0](https://github.com/muhlba91/external-dns-provider-adguard/commit/edd07b057bd621215d16de2279fad1c4a30ee803))
* **deps:** update anchore/sbom-action action to v0.16.0 ([764f274](https://github.com/muhlba91/external-dns-provider-adguard/commit/764f27488b1057b5b39f0688c1f4a30b71ca132b))
* **deps:** update dependency go to v1.22.3 ([d5bea96](https://github.com/muhlba91/external-dns-provider-adguard/commit/d5bea96978cc287c0a3e5120070f726e01b838b8))
* **deps:** update dependency go to v1.22.4 ([268142c](https://github.com/muhlba91/external-dns-provider-adguard/commit/268142c7ca596585d2204ebd20ea25a53131bceb))
* **deps:** update golang.org/x/exp digest to 23cca88 ([74d42ce](https://github.com/muhlba91/external-dns-provider-adguard/commit/74d42cedae203154527b166861f0dbb2e028ff4d))
* **deps:** update golang.org/x/exp digest to 404ba88 ([8dc0d41](https://github.com/muhlba91/external-dns-provider-adguard/commit/8dc0d41332efe9f05a66cea155c2c18f74ec410a))
* **deps:** update golang.org/x/exp digest to 4c93da0 ([3a436ca](https://github.com/muhlba91/external-dns-provider-adguard/commit/3a436ca2ebdffe08caf41587c5b907add3bb78db))
* **deps:** update golang.org/x/exp digest to fc45aab ([2c1cdf0](https://github.com/muhlba91/external-dns-provider-adguard/commit/2c1cdf0538a23738b1bd46e9325a343b394b7bbe))
* **deps:** update golang.org/x/exp digest to fd00a4e ([af2d4a2](https://github.com/muhlba91/external-dns-provider-adguard/commit/af2d4a2cf94114a6d962ff5da03a5e1050de4fed))
* **deps:** update golangci/golangci-lint-action action to v5 ([6ab5bff](https://github.com/muhlba91/external-dns-provider-adguard/commit/6ab5bff0404a143a8a2f9af94d4a50a5114ebeb9))
* **deps:** update golangci/golangci-lint-action action to v6 ([f2f1ec4](https://github.com/muhlba91/external-dns-provider-adguard/commit/f2f1ec4814338193cd36d055225f77f108acc368))
* **deps:** update goreleaser/goreleaser-action action to v6 ([98be643](https://github.com/muhlba91/external-dns-provider-adguard/commit/98be643542cbf059e1f3fa7654169478243d54ee))
* **deps:** update module github.com/caarlos0/env/v11 to v11 ([6c1b2e3](https://github.com/muhlba91/external-dns-provider-adguard/commit/6c1b2e31e4db3bbd50df51e55d8ee0ff32ec8b35))
* **deps:** update module golang.org/x/exp to v0.0.0-20240506185415-9bf2ced13842 ([4813c99](https://github.com/muhlba91/external-dns-provider-adguard/commit/4813c99b03b7a9ae1c4914c086fed0e4709dff9e))
* **deps:** update module sigs.k8s.io/external-dns to v0.14.2 ([ee31e51](https://github.com/muhlba91/external-dns-provider-adguard/commit/ee31e513143849a585095acacb77b6ae816d817a))
* release 5.1.0 ([35f5f4d](https://github.com/muhlba91/external-dns-provider-adguard/commit/35f5f4d6b9ec44289237baa5ace0cce7d2013420))

## [5.0.1](https://github.com/muhlba91/external-dns-provider-adguard/compare/v5.0.0...v5.0.1) (2024-04-21)


### Miscellaneous Chores

* **ci:** update go version ([373a230](https://github.com/muhlba91/external-dns-provider-adguard/commit/373a230444c5b0b707abae63d23080278fea2509))
* **deps:** bump golang.org/x/net from 0.22.0 to 0.23.0 ([76e2f86](https://github.com/muhlba91/external-dns-provider-adguard/commit/76e2f862ba4e24ee184c0d55bcaf83784f06eca3))
* **deps:** update actions/checkout digest to 9bb5618 ([9886481](https://github.com/muhlba91/external-dns-provider-adguard/commit/9886481df80c203d1f545a0e4c6c55df4323ead1))
* **deps:** update actions/checkout digest to b4ffde6 ([121dede](https://github.com/muhlba91/external-dns-provider-adguard/commit/121dede71c3f69fc910c65d897d65174ebe5c79e))
* **deps:** update anchore/sbom-action action to v0.15.10 ([6e7d07d](https://github.com/muhlba91/external-dns-provider-adguard/commit/6e7d07d5a97c12b65f3ba831994555bd9498c2af))
* **deps:** update anchore/sbom-action action to v0.15.9 ([1179791](https://github.com/muhlba91/external-dns-provider-adguard/commit/1179791e1831fe471767ccb18bf74c262c338dd3))
* **deps:** update golang.org/x/exp digest to 93d18d7 ([789352c](https://github.com/muhlba91/external-dns-provider-adguard/commit/789352cbeb7369fc674696f2cde2758ddbe833b7))
* **deps:** update golang.org/x/exp digest to a685a6e ([358fa34](https://github.com/muhlba91/external-dns-provider-adguard/commit/358fa343e3d18b791037c488ca30efd2f2f48b21))
* **deps:** update golang.org/x/exp digest to a85f2c6 ([6cd3cf8](https://github.com/muhlba91/external-dns-provider-adguard/commit/6cd3cf8d489c15e10c929a138589608de361b966))
* **deps:** update golang.org/x/exp digest to c0f41cb ([1e33d3f](https://github.com/muhlba91/external-dns-provider-adguard/commit/1e33d3f9fc4e5498db99922b3a67d0934688948e))
* **deps:** update golang.org/x/exp digest to c7f7c64 ([daf0566](https://github.com/muhlba91/external-dns-provider-adguard/commit/daf056689774f683533ca9e6b724510977f77049))
* **deps:** update golang.org/x/exp digest to fe59bbe ([2b1d7d5](https://github.com/muhlba91/external-dns-provider-adguard/commit/2b1d7d58063719b9882e5b3002c320f526f939db))
* **deps:** update module github.com/caarlos0/env/v11 to v11 ([1dee616](https://github.com/muhlba91/external-dns-provider-adguard/commit/1dee6165545995c7c379f77b1f3c2a3bba91c923))
* **deps:** update module github.com/caarlos0/env/v11 to v11 ([c624a11](https://github.com/muhlba91/external-dns-provider-adguard/commit/c624a116e88a550df884a009a2eaa2773e7e304f))
* **deps:** update module sigs.k8s.io/external-dns to v0.14.1 ([4423371](https://github.com/muhlba91/external-dns-provider-adguard/commit/4423371450e233dbdb668818237933aa28518750))
* **deps:** update sigstore/cosign-installer action to v3.5.0 ([e97c3bc](https://github.com/muhlba91/external-dns-provider-adguard/commit/e97c3bc44777a634da3230de6e162120a2495928))

## [5.0.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v4.0.0...v5.0.0) (2024-03-02)


### ⚠ BREAKING CHANGES

* removes the migration path to the new rules syntax

### Features

* deprecate migration from the old rules syntax to the new syntax ([4afa607](https://github.com/muhlba91/external-dns-provider-adguard/commit/4afa6071ede1327eafaeee975bcf855a53b0cb9e))

## [4.0.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v3.1.0...v4.0.0) (2024-03-02)


### ⚠ BREAKING CHANGES

* new rules syntax - existing rules will be converted

### Bug Fixes

* fixes subdomain handling by introducing a new rules syntax ([d3bf273](https://github.com/muhlba91/external-dns-provider-adguard/commit/d3bf2734223e4c4c939f651c81d4b4a52f8fc12e))


### Miscellaneous Chores

* **ci:** adopt release please for v4 ([05b5262](https://github.com/muhlba91/external-dns-provider-adguard/commit/05b5262f0039bc51b27dac57909eb65c5688c175))
* **deps:** update actions/setup-go action to v5 ([53258a3](https://github.com/muhlba91/external-dns-provider-adguard/commit/53258a3f0813d73fb13d7a6f47fd63303835e12d))
* **deps:** update anchore/sbom-action action to v0.15.0 ([4f3cd3e](https://github.com/muhlba91/external-dns-provider-adguard/commit/4f3cd3ea1cd27f4cb235ef0d2852464ea03b07fd))
* **deps:** update anchore/sbom-action action to v0.15.1 ([923a489](https://github.com/muhlba91/external-dns-provider-adguard/commit/923a489321c704b736d291131c495e777c9074ab))
* **deps:** update anchore/sbom-action action to v0.15.2 ([ab289c9](https://github.com/muhlba91/external-dns-provider-adguard/commit/ab289c96f49fc4e9347fbc0abd5e783f3248a641))
* **deps:** update anchore/sbom-action action to v0.15.3 ([16e5b02](https://github.com/muhlba91/external-dns-provider-adguard/commit/16e5b02e74cc0583c7ad2eaa332d4b29d1f6612c))
* **deps:** update anchore/sbom-action action to v0.15.4 ([2545229](https://github.com/muhlba91/external-dns-provider-adguard/commit/25452290217299c19dce399ec7035fab29f8d941))
* **deps:** update anchore/sbom-action action to v0.15.5 ([9915791](https://github.com/muhlba91/external-dns-provider-adguard/commit/9915791d8c1435ada4d5491ebd8f3b0d2322bd5c))
* **deps:** update anchore/sbom-action action to v0.15.6 ([141b8b0](https://github.com/muhlba91/external-dns-provider-adguard/commit/141b8b063b54184f696ad19282def326920209ac))
* **deps:** update anchore/sbom-action action to v0.15.7 ([3cd37b5](https://github.com/muhlba91/external-dns-provider-adguard/commit/3cd37b516bbc032d892d9807eaa4e1540cb2f18c))
* **deps:** update anchore/sbom-action action to v0.15.8 ([0783b32](https://github.com/muhlba91/external-dns-provider-adguard/commit/0783b32dc0314055830d458bb3026ecf346d01bb))
* **deps:** update golang.org/x/exp digest to 02704c9 ([0525b07](https://github.com/muhlba91/external-dns-provider-adguard/commit/0525b0706dd026356a2abc122d52ee42669c2537))
* **deps:** update golang.org/x/exp digest to 0dcbfd6 ([5bc7a38](https://github.com/muhlba91/external-dns-provider-adguard/commit/5bc7a38fc9a69aa18516103acc6d3297d7a50dfa))
* **deps:** update golang.org/x/exp digest to 1b97071 ([f52c549](https://github.com/muhlba91/external-dns-provider-adguard/commit/f52c54971e091a459df1acaa02c08e930aeb0d96))
* **deps:** update golang.org/x/exp digest to 2c58cdc ([4754108](https://github.com/muhlba91/external-dns-provider-adguard/commit/47541080949f3342920e542ef6bd24b384c128bc))
* **deps:** update golang.org/x/exp digest to 6522937 ([de71206](https://github.com/muhlba91/external-dns-provider-adguard/commit/de712068b9b82d9b7b8439c11011541ebb1c4b89))
* **deps:** update golang.org/x/exp digest to 73b9e39 ([49111d1](https://github.com/muhlba91/external-dns-provider-adguard/commit/49111d1badc21ad9f00eaf25cef04e4d8064b9ae))
* **deps:** update golang.org/x/exp digest to 814bf88 ([5eb7e15](https://github.com/muhlba91/external-dns-provider-adguard/commit/5eb7e1532d2d0573b2c8d9bbd36f41094feb3fe4))
* **deps:** update golang.org/x/exp digest to aacd6d4 ([d6968a0](https://github.com/muhlba91/external-dns-provider-adguard/commit/d6968a0eb79ad700fd2be8f4bc88ac6d75424a7e))
* **deps:** update golang.org/x/exp digest to be819d1 ([8b4bef0](https://github.com/muhlba91/external-dns-provider-adguard/commit/8b4bef0e6d3c38950f42e3e6579fc9c83868bb6a))
* **deps:** update golang.org/x/exp digest to db7319d ([08077cc](https://github.com/muhlba91/external-dns-provider-adguard/commit/08077cc4fcfe1aac30a4276345cb211bf8be1d51))
* **deps:** update golang.org/x/exp digest to dc181d7 ([2e192c1](https://github.com/muhlba91/external-dns-provider-adguard/commit/2e192c14dc9079572e1f9b87d7adcffab61a7c3e))
* **deps:** update golang.org/x/exp digest to ec58324 ([d197313](https://github.com/muhlba91/external-dns-provider-adguard/commit/d19731334e7a64f1930f2d4b67d19747f1bffd32))
* **deps:** update golang.org/x/exp digest to f3f8817 ([433160f](https://github.com/muhlba91/external-dns-provider-adguard/commit/433160f63c5ccee5d56bd319901b2c9df86d6969))
* **deps:** update golangci/golangci-lint-action action to v4 ([a150d20](https://github.com/muhlba91/external-dns-provider-adguard/commit/a150d20d2735749c530fd770d691f22d2e534275))
* **deps:** update google-github-actions/release-please-action action to v4 ([aa61995](https://github.com/muhlba91/external-dns-provider-adguard/commit/aa61995b64ca00d01993785a061bdfd9f0321aa3))
* **deps:** update module github.com/go-chi/chi/v5 to v5.0.11 ([51209c2](https://github.com/muhlba91/external-dns-provider-adguard/commit/51209c266b5b2abd3d776468d05532ff38e5460f))
* **deps:** update module github.com/go-chi/chi/v5 to v5.0.12 ([a47726d](https://github.com/muhlba91/external-dns-provider-adguard/commit/a47726dc3e13245ad0f2e63fdb5ad90b0c1e5450))
* **deps:** update module github.com/stretchr/testify to v1.9.0 ([fed5a11](https://github.com/muhlba91/external-dns-provider-adguard/commit/fed5a1155d7e8a987710fa84d0470aa102ef941d))
* **deps:** update sigstore/cosign-installer action to v3.3.0 ([520316d](https://github.com/muhlba91/external-dns-provider-adguard/commit/520316d9626c54c3b0b2a33c001b0c7adee6e1e6))
* **deps:** update sigstore/cosign-installer action to v3.4.0 ([df22d7e](https://github.com/muhlba91/external-dns-provider-adguard/commit/df22d7e72bf609dcda43571d4bd30ffe03d09315))

## [3.1.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v3.0.0...v3.1.0) (2023-11-11)


### Features

* change health endpoint to /healthz ([29e9033](https://github.com/muhlba91/external-dns-provider-adguard/commit/29e903324a7e698797cb50b2e60ed681577503d6))


### Miscellaneous Chores

* **deps:** update golang.org/x/exp digest to 9a3e603 ([d2aaee5](https://github.com/muhlba91/external-dns-provider-adguard/commit/d2aaee5c57827876ff635320b9e2936dfdf5b383))

## [3.0.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v2.0.0...v3.0.0) (2023-11-09)


### Bug Fixes

* fix rule creation ([2c489d4](https://github.com/muhlba91/external-dns-provider-adguard/commit/2c489d45860ec0737d69d716882cdbe6355f9ee7))

## [2.0.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v1.0.1...v2.0.0) (2023-11-09)


### Bug Fixes

* fix release docker images ([593192a](https://github.com/muhlba91/external-dns-provider-adguard/commit/593192aec9d3448ec5fbce0a1039936550b609ad))

## [1.0.1](https://github.com/muhlba91/external-dns-provider-adguard/compare/v1.0.0...v1.0.1) (2023-11-09)


### Bug Fixes

* fix release permissions ([2c16420](https://github.com/muhlba91/external-dns-provider-adguard/commit/2c16420114023fca85c6f5fdd31080799db6fbe5))

## [1.0.0](https://github.com/muhlba91/external-dns-provider-adguard/compare/v0.1.0...v1.0.0) (2023-11-09)


### Features

* add arm v7 support ([44e6e5d](https://github.com/muhlba91/external-dns-provider-adguard/commit/44e6e5d9d134e22959d62af1cf7bb0b2243421ad))
* initial version ([314a602](https://github.com/muhlba91/external-dns-provider-adguard/commit/314a602080d82bba6ede2ff1b0fa0c165303470c))
* support all external-dns records; fix [#12](https://github.com/muhlba91/external-dns-provider-adguard/issues/12) ([b455a9d](https://github.com/muhlba91/external-dns-provider-adguard/commit/b455a9dc6e3d1cccca2c8f2beb5c3c7c71021fe4))
* support arbitrary TXT records; fix [#13](https://github.com/muhlba91/external-dns-provider-adguard/issues/13) ([f2090b6](https://github.com/muhlba91/external-dns-provider-adguard/commit/f2090b6d1ed40bf167298f8f52d6e9afc05528e0))


### Bug Fixes

* initial commit ([fd0f1e3](https://github.com/muhlba91/external-dns-provider-adguard/commit/fd0f1e329a25ebf5996524b519a4c0ce84ecda1d))


### Miscellaneous Chores

* **deps:** update actions/checkout digest to b4ffde6 ([69b0901](https://github.com/muhlba91/external-dns-provider-adguard/commit/69b090183a091844785edb920c53ecfff3df487f))
* **deps:** update env to v10 ([a6523eb](https://github.com/muhlba91/external-dns-provider-adguard/commit/a6523eb63153feb9681c105535d79e176044b5b6))
* **deps:** update golang.org/x/exp digest to 2478ac8 ([d955d8d](https://github.com/muhlba91/external-dns-provider-adguard/commit/d955d8dd218f2a1dcd3af0708ee078371ebe6c7a))
* **deps:** update module github.com/caarlos0/env/v8 to v10 ([0785890](https://github.com/muhlba91/external-dns-provider-adguard/commit/078589021f3ffcc466c7f9964a082110203d457e))
* **deps:** update module github.com/go-chi/chi/v5 to v5.0.10 ([027cc50](https://github.com/muhlba91/external-dns-provider-adguard/commit/027cc50972bf08d867c4f8699200ca0a40c03786))
* **deps:** update module sigs.k8s.io/external-dns to v0.14.0 ([fd0a900](https://github.com/muhlba91/external-dns-provider-adguard/commit/fd0a900843f32cd43048f7cea036483fa13284cf))
* **deps:** update sigs.k8s.io/external-dns digest to 9f7167f ([afdd366](https://github.com/muhlba91/external-dns-provider-adguard/commit/afdd366b74e5f417006406e43b78f034a181d139))
* **deps:** update sigstore/cosign-installer action to v3.2.0 ([7631196](https://github.com/muhlba91/external-dns-provider-adguard/commit/76311961c0d786e2a6a2fcc9c489dbe5dba68d42))
* release 1.0.0 ([fc6232d](https://github.com/muhlba91/external-dns-provider-adguard/commit/fc6232d3f51f8dacc073cc93327cdb9d9c606508))
