# Changelog

All notable changes to this project will be documented in this file.

## [0.40.0](https://github.com/inference-gateway/operator/compare/v0.39.2...v0.40.0) (2026-12-07)

### ✨ Features

* **gateway:** add spec.telemetry.metrics.host ([#420](https://github.com/inference-gateway/operator/issues/420)) ([675c311](https://github.com/inference-gateway/operator/commit/675c31118dcfac3880e77d48a21f48471e3987ac)), closes [#417](https://github.com/inference-gateway/operator/issues/417)

### 🐛 Bug Fixes

* **controller:** stop following redirects from workload endpoints ([#419](https://github.com/inference-gateway/operator/issues/419)) ([efe3e45](https://github.com/inference-gateway/operator/commit/efe3e45833e18e2e91e3a2b3d4e4d54c01ab46be))

### 👷 CI

* drop persisted checkout creds and verify ctlptl checksum ([#418](https://github.com/inference-gateway/operator/issues/418)) ([f80b8fe](https://github.com/inference-gateway/operator/commit/f80b8feac01d9d3b3c6f65c067cde54cc955c47b))

## [0.39.2](https://github.com/inference-gateway/operator/compare/v0.39.1...v0.39.2) (2026-12-06)

### ♻️ Improvements

* **agent:** single agentPort helper and agentServiceURL ([#412](https://github.com/inference-gateway/operator/issues/412)) ([5657959](https://github.com/inference-gateway/operator/commit/56579593bec996425319ff4757cddfd1c43072f9))
* **examples:** bump mcp-memory-server alpine to 3.25 ([#411](https://github.com/inference-gateway/operator/issues/411)) ([713fe77](https://github.com/inference-gateway/operator/commit/713fe77e4e0847936638a591bb74e485477a39ee))
* **mcp:** reuse shared createOrUpdateDeployment helper ([#413](https://github.com/inference-gateway/operator/issues/413)) ([acaad12](https://github.com/inference-gateway/operator/commit/acaad1260d4baab50a69804dba493c0ed9533f0f)), closes [#405](https://github.com/inference-gateway/operator/issues/405)
* **mcp:** share server port and URL helpers with discovery ([#410](https://github.com/inference-gateway/operator/issues/410)) ([4c03108](https://github.com/inference-gateway/operator/commit/4c03108080922c05d6f5905e25c9373663ebffe0)), closes [#406](https://github.com/inference-gateway/operator/issues/406)
* **orchestrator:** share configmap upsert and receiver port ([#414](https://github.com/inference-gateway/operator/issues/414)) ([29a490b](https://github.com/inference-gateway/operator/commit/29a490b5b51d3f80ad945560f42c7754d521e26d)), closes [#408](https://github.com/inference-gateway/operator/issues/408)

### 👷 CI

* **deps:** bump rancher/k3s ([#404](https://github.com/inference-gateway/operator/issues/404)) ([ecdb396](https://github.com/inference-gateway/operator/commit/ecdb3962ffbdbaa2f3099217f91d6d391b980235))

### 🔧 Miscellaneous

* **deps:** bump flox dependencies to latest ([#403](https://github.com/inference-gateway/operator/issues/403)) ([d96dd66](https://github.com/inference-gateway/operator/commit/d96dd669cded1dd5ec20c49cfff45660cbc747f0))

## [0.39.1](https://github.com/inference-gateway/operator/compare/v0.39.0...v0.39.1) (2026-12-05)

### 📚 Documentation

* name Taskfile.yaml in AGENTS.md ([#402](https://github.com/inference-gateway/operator/issues/402)) ([fea9b54](https://github.com/inference-gateway/operator/commit/fea9b54192c97b78742d234c5eb06565b2ab53fb))

## [0.39.0](https://github.com/inference-gateway/operator/compare/v0.38.0...v0.39.0) (2026-12-05)

### ✨ Features

* **gateway:** add spec.transcriptions to turn the transcriptions api on ([#401](https://github.com/inference-gateway/operator/issues/401)) ([8acbb00](https://github.com/inference-gateway/operator/commit/8acbb004887fd9daf78e07ec4c415ce7d8e49364))
* **gateway:** run gateway pods as nonroot with a writable home ([#396](https://github.com/inference-gateway/operator/issues/396)) ([59f1ad2](https://github.com/inference-gateway/operator/commit/59f1ad2e30b7a7402ff24b27a816483514017a94))
* **security:** restricted security contexts for operator and workloads ([#388](https://github.com/inference-gateway/operator/issues/388)) ([e5d3f25](https://github.com/inference-gateway/operator/commit/e5d3f259ede8a22085a7e9fd683cc68f6572f6f8))
* **security:** serve operator metrics over authenticated https ([#395](https://github.com/inference-gateway/operator/issues/395)) ([692b2e3](https://github.com/inference-gateway/operator/commit/692b2e31cec4dd8c4b70ac5b88fc9258318c0248))

### ♻️ Improvements

* **build:** bump controller-gen to v0.23.0 and dedupe tool pins ([#397](https://github.com/inference-gateway/operator/issues/397)) ([00e6596](https://github.com/inference-gateway/operator/commit/00e6596c3f69f648966fee5123080f73fb073659))
* **controller:** share one createOrUpdateDeployment helper ([#387](https://github.com/inference-gateway/operator/issues/387)) ([bfda8c3](https://github.com/inference-gateway/operator/commit/bfda8c346f90effb70c824edde89969408f58bbf))
* **controller:** share service discovery list and watch helpers ([#394](https://github.com/inference-gateway/operator/issues/394)) ([4016c8b](https://github.com/inference-gateway/operator/commit/4016c8b713347cec0d492745f2cdbb5f98466fc5))
* **controller:** use meta.SetStatusCondition for conditions ([#392](https://github.com/inference-gateway/operator/issues/392)) ([a4d341e](https://github.com/inference-gateway/operator/commit/a4d341e050f181c69cfb9a745ade42739d8db7d6))
* **test:** bump gateway-api, agent-sandbox and envoy gateway pins ([#398](https://github.com/inference-gateway/operator/issues/398)) ([166ca62](https://github.com/inference-gateway/operator/commit/166ca623105306885ec8dfb69609d028e4029e08)), closes [#383](https://github.com/inference-gateway/operator/issues/383)

### 🐛 Bug Fixes

* **security:** cap outbound HTTP response body sizes ([#393](https://github.com/inference-gateway/operator/issues/393)) ([a28401c](https://github.com/inference-gateway/operator/commit/a28401c987564ce9bcc6567975f19f58d4f29d64))

### 👷 CI

* **deps:** bump sigstore/cosign-installer ([#385](https://github.com/inference-gateway/operator/issues/385)) ([d59111b](https://github.com/inference-gateway/operator/commit/d59111b45ac5e139c687ade890d7fe5b8713f323))
* **deps:** bump the gomod group with 3 updates ([#384](https://github.com/inference-gateway/operator/issues/384)) ([ffe2374](https://github.com/inference-gateway/operator/commit/ffe237444d778579c42f62a08ca8f90d241dd188))
* **security:** minimize workflow permissions ([#390](https://github.com/inference-gateway/operator/issues/390)) ([aabf3d5](https://github.com/inference-gateway/operator/commit/aabf3d5bf1ac291291eadea28e48162e9077c16d))
* set up orchestrators from repos.yaml ([#389](https://github.com/inference-gateway/operator/issues/389)) ([98f9d1c](https://github.com/inference-gateway/operator/commit/98f9d1cf1007716c508672fa63c1396bbcb807cd))
* set up orchestrators from repos.yaml ([#399](https://github.com/inference-gateway/operator/issues/399)) ([556b197](https://github.com/inference-gateway/operator/commit/556b197a56015f09951eab6dfa642963bd0d41ea))

## [0.38.0](https://github.com/inference-gateway/operator/compare/v0.37.1...v0.38.0) (2026-11-29)

### ✨ Features

* **gateway:** add telemetry.teamFromClaim for the team label on metrics ([#374](https://github.com/inference-gateway/operator/issues/374)) ([475c6f2](https://github.com/inference-gateway/operator/commit/475c6f270fe3aaa75e923aa5b1047356a01195ce)), closes [#373](https://github.com/inference-gateway/operator/issues/373)

### ♻️ Improvements

* apply code readability guidelines ([#367](https://github.com/inference-gateway/operator/issues/367)) ([d351ee7](https://github.com/inference-gateway/operator/commit/d351ee7b5c3817366c6d3f7577a45dbf13e913ec))
* **examples:** single-feature daemon and orchestrator examples ([#369](https://github.com/inference-gateway/operator/issues/369)) ([35a3a54](https://github.com/inference-gateway/operator/commit/35a3a54fb7bf7bae8ad6a8736ac48e320e147aa8))

### 👷 CI

* **deps:** bump sigs.k8s.io/controller-runtime ([#371](https://github.com/inference-gateway/operator/issues/371)) ([71f04f4](https://github.com/inference-gateway/operator/commit/71f04f4d82159d605b9df762dcfb105bd9e02c25))
* **deps:** bump the github-actions group with 2 updates ([#372](https://github.com/inference-gateway/operator/issues/372)) ([3fa3c72](https://github.com/inference-gateway/operator/commit/3fa3c721241ae2d4aa9f880ea1b19e3ab68e9d98))

### 📚 Documentation

* **agents:** add code readability guidelines ([#365](https://github.com/inference-gateway/operator/issues/365)) ([16045b3](https://github.com/inference-gateway/operator/commit/16045b31518e90dc030cbae206eba70caa97c050))
* **agents:** document gpu providers, shared pod spec and test CRD fetches ([#370](https://github.com/inference-gateway/operator/issues/370)) ([05c1991](https://github.com/inference-gateway/operator/commit/05c1991bf8d1b04a4515f5b9ba1f02b16fdcd7eb))

## [0.37.1](https://github.com/inference-gateway/operator/compare/v0.37.0...v0.37.1) (2026-11-17)

### 🐛 Bug Fixes

* **gateway:** apply server and mcp request timeouts to the gateway env ([#363](https://github.com/inference-gateway/operator/issues/363)) ([03322a4](https://github.com/inference-gateway/operator/commit/03322a45749532b63fe48d2f5efa15c1e75a4b2c))

### 👷 CI

* align Dependabot schedule and grouping ([#350](https://github.com/inference-gateway/operator/issues/350)) ([a9ec246](https://github.com/inference-gateway/operator/commit/a9ec246b2dc4c4574e8dc6a345369da9c07e84dd))
* **deps:** bump go.opentelemetry.io/otel/sdk from 1.45.0 to 1.47.0 ([#346](https://github.com/inference-gateway/operator/issues/346)) ([c98a06c](https://github.com/inference-gateway/operator/commit/c98a06c9529282b5e69b18924fa57241d3bfd88f))
* set up orchestrators from repos.yaml ([#351](https://github.com/inference-gateway/operator/issues/351)) ([99c4f6b](https://github.com/inference-gateway/operator/commit/99c4f6bf2355e0c64024479046d5fdaa517d21e4))

### 📚 Documentation

* add guardrails, mtls, agent mcp and receiver examples ([#364](https://github.com/inference-gateway/operator/issues/364)) ([f8dbeec](https://github.com/inference-gateway/operator/commit/f8dbeecd32d955c3873324fe0ae4ffccf5cbd30d))
* Add Mirelo and Webwright to provider list and correct FAQ namespace advice ([#353](https://github.com/inference-gateway/operator/issues/353)) ([0c5ff1f](https://github.com/inference-gateway/operator/commit/0c5ff1f5149be3055f589bbc7fc87ff4e8c23e12))
* align gateway, agent and install docs with the controllers ([#362](https://github.com/inference-gateway/operator/issues/362)) ([4ba29fe](https://github.com/inference-gateway/operator/commit/4ba29fe855ab1eae8f3b4b0714abd253d2195b4a)), closes [#357](https://github.com/inference-gateway/operator/issues/357)
* **orchestrator:** fix example secret namespace and mcp build step ([#360](https://github.com/inference-gateway/operator/issues/360)) ([3d7319c](https://github.com/inference-gateway/operator/commit/3d7319c7c0c7460f10885a549536ca1d5fcc7f39))
* **providers:** document mirelo and webwright ([#344](https://github.com/inference-gateway/operator/issues/344)) ([7f410fd](https://github.com/inference-gateway/operator/commit/7f410fdfcfc0534936d629f00a3736e3c7e6ce8b))
* use lowercase commit subjects in AGENTS.md examples ([#354](https://github.com/inference-gateway/operator/issues/354)) ([c0d20cb](https://github.com/inference-gateway/operator/commit/c0d20cbdc70ecb832d76ce3fe8d940041655044f))
* wire gpu example through openai and drop custom provider ([#361](https://github.com/inference-gateway/operator/issues/361)) ([c613bee](https://github.com/inference-gateway/operator/commit/c613bee8135e654af0b9513876d577ad8b492422))

### 🔧 Miscellaneous

* **deps:** bump flox dependencies to latest ([#348](https://github.com/inference-gateway/operator/issues/348)) ([baaeb1e](https://github.com/inference-gateway/operator/commit/baaeb1e3e3fa9f7d2cc758564cbac80f97935c96))
* **deps:** bump flox dependencies to latest ([#349](https://github.com/inference-gateway/operator/issues/349)) ([9dfad6d](https://github.com/inference-gateway/operator/commit/9dfad6d513a05c79dfeb4a3525a2b15c75992a28))

## [0.37.0](https://github.com/inference-gateway/operator/compare/v0.36.0...v0.37.0) (2026-11-12)

### ✨ Features

* **gateway:** add spec.audio to turn the Audio API on ([#343](https://github.com/inference-gateway/operator/issues/343)) ([0be48e4](https://github.com/inference-gateway/operator/commit/0be48e4fb02344f45acea2549094ba7a0f122ead))

### 🔧 Miscellaneous

* **providers:** sync the provider list with the schema ([#342](https://github.com/inference-gateway/operator/issues/342)) ([1232e29](https://github.com/inference-gateway/operator/commit/1232e290eaebc77b6710d895d44a76db07c2bb33))

## [0.36.0](https://github.com/inference-gateway/operator/compare/v0.35.0...v0.36.0) (2026-11-10)

### ✨ Features

* **orchestrator:** mount existing claims into a sandbox ([#340](https://github.com/inference-gateway/operator/issues/340)) ([d449297](https://github.com/inference-gateway/operator/commit/d4492977ee448bbc89e34efa1e9de1a7b0db73bb)), closes [#339](https://github.com/inference-gateway/operator/issues/339)

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.308 -> 2.1.318 ([#338](https://github.com/inference-gateway/operator/issues/338)) ([9501dcd](https://github.com/inference-gateway/operator/commit/9501dcd21cc873032bb9a7dba16db8a7768637a3))

## [0.35.0](https://github.com/inference-gateway/operator/compare/v0.34.1...v0.35.0) (2026-11-09)

### ✨ Features

* **orchestrator:** boot sandboxes with cloud-init user-data ([#337](https://github.com/inference-gateway/operator/issues/337)) ([7f32025](https://github.com/inference-gateway/operator/commit/7f32025a6d7bbf1ace6f4312ab8198136ad90df7))

## [0.34.1](https://github.com/inference-gateway/operator/compare/v0.34.0...v0.34.1) (2026-11-09)

### ♻️ Improvements

* bump go toolchain to 1.27.3 ([#336](https://github.com/inference-gateway/operator/issues/336)) ([5736c20](https://github.com/inference-gateway/operator/commit/5736c20c2e8047cebde7f10eabae314fb014c244))

### 👷 CI

* **deps:** bump rancher/k3s ([#333](https://github.com/inference-gateway/operator/issues/333)) ([5f2fe36](https://github.com/inference-gateway/operator/commit/5f2fe36cafca62e8006bac843caeacc835b63545))
* **deps:** bump the github-actions group with 2 updates ([#334](https://github.com/inference-gateway/operator/issues/334)) ([ea2eb29](https://github.com/inference-gateway/operator/commit/ea2eb29d0324b5eec6aaebf707f08e419bbe3b48))
* **deps:** bump the gomod group with 2 updates ([#335](https://github.com/inference-gateway/operator/issues/335)) ([96a8875](https://github.com/inference-gateway/operator/commit/96a88756cc8e77f8da9abab9a4599e060473ddb5))

## [0.34.0](https://github.com/inference-gateway/operator/compare/v0.33.0...v0.34.0) (2026-11-09)

### ✨ Features

* **orchestrator:** give spec.mcp.servers tool filters and a timeout ([#332](https://github.com/inference-gateway/operator/issues/332)) ([9fd2f47](https://github.com/inference-gateway/operator/commit/9fd2f47083bf04d1aaeab82c7021f42e9ecbabd9))

## [0.33.0](https://github.com/inference-gateway/operator/compare/v0.32.0...v0.33.0) (2026-11-08)

### ✨ Features

* **gateway:** tune MCP health polling with spec.mcp.healthCheck ([#328](https://github.com/inference-gateway/operator/issues/328)) ([ff0867c](https://github.com/inference-gateway/operator/commit/ff0867c42b60c944a3f7d20781d75aabaf06b343))
* **orchestrator:** give spec.mcp.servers names and headers in the pod's mcp.yaml ([#324](https://github.com/inference-gateway/operator/issues/324)) ([56f4ff8](https://github.com/inference-gateway/operator/commit/56f4ff8abb14a772c508272e4c2618ba658a1c9c)), closes [#321](https://github.com/inference-gateway/operator/issues/321)
* **orchestrator:** pass through binding Service annotations and labels ([#320](https://github.com/inference-gateway/operator/issues/320)) ([d543db8](https://github.com/inference-gateway/operator/commit/d543db83eb72ad16939106d4e7a704568245240f))

### ♻️ Improvements

* **orchestrator:** export the status contract from api/v1alpha1 ([#330](https://github.com/inference-gateway/operator/issues/330)) ([4b5d854](https://github.com/inference-gateway/operator/commit/4b5d85402a6e50881ecf8851fdfbbf477a97d110))

### 🐛 Bug Fixes

* **examples:** serve the example MCP servers over stateless MCP 2026-07-28 ([#325](https://github.com/inference-gateway/operator/issues/325)) ([6d34978](https://github.com/inference-gateway/operator/commit/6d3497825af7c888368f6b663da6071944e8f1d7)), closes [#323](https://github.com/inference-gateway/operator/issues/323)
* **samples:** make the Gateway and MCP samples pass CRD validation ([#329](https://github.com/inference-gateway/operator/issues/329)) ([e2e5d2a](https://github.com/inference-gateway/operator/commit/e2e5d2af119696f6ffe6929c8a306e4e1854e1fe))

### 👷 CI

* **deps:** bump the gomod group with 4 updates ([#319](https://github.com/inference-gateway/operator/issues/319)) ([67f1bde](https://github.com/inference-gateway/operator/commit/67f1bdec5c9b11d82b27a5fde5ac124faf2ae6e8))

## [0.32.0](https://github.com/inference-gateway/operator/compare/v0.31.0...v0.32.0) (2026-11-01)

### ✨ Features

* **pod:** add sidecar containers and volumes to spec.pod ([#317](https://github.com/inference-gateway/operator/issues/317)) ([5f2f658](https://github.com/inference-gateway/operator/commit/5f2f65838ecf31b997d913a6989b0e9c5b049393))

## [0.31.0](https://github.com/inference-gateway/operator/compare/v0.30.0...v0.31.0) (2026-11-01)

### ✨ Features

* **gateway:** express mutual TLS in both directions ([#313](https://github.com/inference-gateway/operator/issues/313)) ([3cd4b24](https://github.com/inference-gateway/operator/commit/3cd4b2473dbcde41403219b9bd6a8febf174c3ab)), closes [#311](https://github.com/inference-gateway/operator/issues/311)
* **gateway:** validate mutual TLS field combinations ([#315](https://github.com/inference-gateway/operator/issues/315)) ([d43a7ea](https://github.com/inference-gateway/operator/commit/d43a7ea1b64309af2959503816dbc368a54ed323))

### 🐛 Bug Fixes

* **gateway:** probe over HTTPS when spec.server.tls is on ([#312](https://github.com/inference-gateway/operator/issues/312)) ([2e3400c](https://github.com/inference-gateway/operator/commit/2e3400c44501ae219eace2c28f9caefc071cdf86))

## [0.30.0](https://github.com/inference-gateway/operator/compare/v0.29.0...v0.30.0) (2026-10-31)

### ✨ Features

* **api:** add spec.pod to Gateway, Agent and MCP ([#309](https://github.com/inference-gateway/operator/issues/309)) ([62e951b](https://github.com/inference-gateway/operator/commit/62e951b25a1bf066e481acd632b218dead213d07))

## [0.29.0](https://github.com/inference-gateway/operator/compare/v0.28.1...v0.29.0) (2026-10-31)

### ✨ Features

* **orchestrator:** link a Gateway and park it while suspended ([#307](https://github.com/inference-gateway/operator/issues/307)) ([b03c9bd](https://github.com/inference-gateway/operator/commit/b03c9bd1d92e19d8f3cf7a3ba8e18c7fa2fdc890))

### 🐛 Bug Fixes

* **gateway:** default spec.server and name the service port in status.url ([#306](https://github.com/inference-gateway/operator/issues/306)) ([d7b1792](https://github.com/inference-gateway/operator/commit/d7b1792b98f9baae9a25ad1439abb74a03dca671))

## [0.28.1](https://github.com/inference-gateway/operator/compare/v0.28.0...v0.28.1) (2026-10-31)

### 🐛 Bug Fixes

* **orchestrator:** keep the image entrypoint, pass daemon as arg ([#303](https://github.com/inference-gateway/operator/issues/303)) ([98b0f26](https://github.com/inference-gateway/operator/commit/98b0f263112f3b2862d453f3cda0defefa58f7d3)), closes [#302](https://github.com/inference-gateway/operator/issues/302)

## [0.28.0](https://github.com/inference-gateway/operator/compare/v0.27.1...v0.28.0) (2026-10-31)

### ✨ Features

* **orchestrator:** run the daemon in an agent-sandbox Sandbox with runtime: Sandbox ([#301](https://github.com/inference-gateway/operator/issues/301)) ([63386e2](https://github.com/inference-gateway/operator/commit/63386e22b4818c01ce86464ba38345ee183e6a18)), closes [#298](https://github.com/inference-gateway/operator/issues/298)
* **orchestrator:** run the full infer daemon with optional channels and the AG-UI binding ([#300](https://github.com/inference-gateway/operator/issues/300)) ([fa7d927](https://github.com/inference-gateway/operator/commit/fa7d92778fe3495c71fe5fb8e9c0ee066ab4f2f4)), closes [#297](https://github.com/inference-gateway/operator/issues/297)

### 🐛 Bug Fixes

* **orchestrator:** run infer daemon instead of the removed channels-manager ([#299](https://github.com/inference-gateway/operator/issues/299)) ([62a6af7](https://github.com/inference-gateway/operator/commit/62a6af7393fb796e68587d1763026a6c59e29940)), closes [#296](https://github.com/inference-gateway/operator/issues/296), references [inference-gateway/cli#1051](https://github.com/inference-gateway/cli/issues/1051)

### 👷 CI

* **deps:** bump actions/setup-node ([#288](https://github.com/inference-gateway/operator/issues/288)) ([d98dcb2](https://github.com/inference-gateway/operator/commit/d98dcb25f2e09b0b54257eccf062670d81dd2735))
* **deps:** bump docker/login-action ([#293](https://github.com/inference-gateway/operator/issues/293)) ([5f0cef1](https://github.com/inference-gateway/operator/commit/5f0cef1c07d8fdbd993ade7a02d1223a9dce2dbc))
* **deps:** bump github.com/onsi/ginkgo/v2 ([#289](https://github.com/inference-gateway/operator/issues/289)) ([03684df](https://github.com/inference-gateway/operator/commit/03684df37236b82cd1b42d75b4667435352fb3fc))
* **deps:** bump rancher/k3s ([#283](https://github.com/inference-gateway/operator/issues/283)) ([d58b0db](https://github.com/inference-gateway/operator/commit/d58b0dbbd4f72e538383bf60b2beb92421b0ff79))
* **deps:** bump sigs.k8s.io/controller-runtime ([#284](https://github.com/inference-gateway/operator/issues/284)) ([4dc8bc9](https://github.com/inference-gateway/operator/commit/4dc8bc90a02c7d48b60bf30c2810bf3eab55cc1d))
* **deps:** bump sigs.k8s.io/gateway-api ([#287](https://github.com/inference-gateway/operator/issues/287)) ([262ff14](https://github.com/inference-gateway/operator/commit/262ff14a4964e306375425200c655625c3fd94f6))
* **deps:** bump the github-actions group with 2 updates ([#290](https://github.com/inference-gateway/operator/issues/290)) ([cf4c07b](https://github.com/inference-gateway/operator/commit/cf4c07b96b4e7b49ab1ba6e2125415d026ea9e52))
* **release:** label issues and PRs shipped in an rc with rc ([#295](https://github.com/inference-gateway/operator/issues/295)) ([25cac50](https://github.com/inference-gateway/operator/commit/25cac50ab7ef1be8ad21b0ce54ce883b44c1966e))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.285 -> 2.1.289 ([#285](https://github.com/inference-gateway/operator/issues/285)) ([5e36bc7](https://github.com/inference-gateway/operator/commit/5e36bc7ea3e501b0d35ce632c02fd533eea945a8))
* **deps:** bump claude-code 2.1.289 -> 2.1.296 ([#291](https://github.com/inference-gateway/operator/issues/291)) ([eb53de2](https://github.com/inference-gateway/operator/commit/eb53de29a6e13f627a28bef108a67117990241ab))
* **deps:** bump claude-code 2.1.296 -> 2.1.308 ([#294](https://github.com/inference-gateway/operator/issues/294)) ([025a54a](https://github.com/inference-gateway/operator/commit/025a54a86ae0de6a198c60e9f9c574888ad76667))
* **deps:** bump infer CLI v0.221.1 -> v0.226.0 ([#286](https://github.com/inference-gateway/operator/issues/286)) ([505d489](https://github.com/inference-gateway/operator/commit/505d48938fde18f4cfdf980bfbc4204904f05a90))
* **deps:** bump infer CLI v0.226.0 -> v0.231.1 ([#292](https://github.com/inference-gateway/operator/issues/292)) ([490b5af](https://github.com/inference-gateway/operator/commit/490b5af4639c0290950f590d8f6c2bf1a0dd321f))

## [0.27.1](https://github.com/inference-gateway/operator/compare/v0.27.0...v0.27.1) (2026-10-04)

### ♻️ Improvements

* bump go toolchain to 1.26.8 ([#282](https://github.com/inference-gateway/operator/issues/282)) ([949858a](https://github.com/inference-gateway/operator/commit/949858af5995c0471b0ddef7342862436f24ff1b))

### 🐛 Bug Fixes

* **gateway:** pass server and metrics ports to container ([#279](https://github.com/inference-gateway/operator/issues/279)) ([d3e3915](https://github.com/inference-gateway/operator/commit/d3e3915a5333529a4471ae371b87cf7ceee2e630))
* **gateway:** skip providers without an env block ([#278](https://github.com/inference-gateway/operator/issues/278)) ([b069167](https://github.com/inference-gateway/operator/commit/b0691670c056294723f8553dc4a9e4905c5aefbf))

### 📚 Documentation

* **agents:** add code readability guidelines ([#275](https://github.com/inference-gateway/operator/issues/275)) ([6b6a444](https://github.com/inference-gateway/operator/commit/6b6a44461fa20448102e7f5bf768eede97b0dd26))
* correct gateway auth and tracing claims ([#276](https://github.com/inference-gateway/operator/issues/276)) ([9f79f76](https://github.com/inference-gateway/operator/commit/9f79f764f816ea0f3a38a5044da03f3bbe72d53d))
* fix gateway label selector and orchestrator snippets ([#280](https://github.com/inference-gateway/operator/issues/280)) ([bb93ed2](https://github.com/inference-gateway/operator/commit/bb93ed297521a54a50d92f864d2391563ccbbd0d))
* **readme:** document gateway spec.a2a support ([#277](https://github.com/inference-gateway/operator/issues/277)) ([aad725c](https://github.com/inference-gateway/operator/commit/aad725cada0d19a8dd2438a98d1ecb2e179b5321))

## [0.27.0](https://github.com/inference-gateway/operator/compare/v0.26.0...v0.27.0) (2026-10-03)

### ✨ Features

* **gateway:** add spec.a2a with Agent CR discovery ([#269](https://github.com/inference-gateway/operator/issues/269)) ([e707643](https://github.com/inference-gateway/operator/commit/e707643f48f87d6b1e8946541b97f26294b50755))

### 🐛 Bug Fixes

* **gateway:** apply service type and annotations ([#260](https://github.com/inference-gateway/operator/issues/260)) ([1a78570](https://github.com/inference-gateway/operator/commit/1a785705283a7c48e6d3c923c1f22c2970335d2d))

### 👷 CI

* **deps:** bump the gomod group with 4 updates ([#263](https://github.com/inference-gateway/operator/issues/263)) ([8c30df5](https://github.com/inference-gateway/operator/commit/8c30df5d0fdb617e628ab839bcbd6590f2269ed6))

### 📚 Documentation

* **agents:** add code readability guidelines ([#261](https://github.com/inference-gateway/operator/issues/261)) ([1b8157d](https://github.com/inference-gateway/operator/commit/1b8157ddd832ea16eef5c96259eff67b4929c1e6))
* **agents:** add code readability guidelines ([#262](https://github.com/inference-gateway/operator/issues/262)) ([41c8e79](https://github.com/inference-gateway/operator/commit/41c8e794020571384adbbb8198c2ee6cc51e7bf3))
* document gateway api crds and namespace label ([#258](https://github.com/inference-gateway/operator/issues/258)) ([a49a634](https://github.com/inference-gateway/operator/commit/a49a634a86ad16d52c1a0a315ac0607eb54dd38e))
* fix install docs pinned version and stale claims ([#257](https://github.com/inference-gateway/operator/issues/257)) ([849e6f5](https://github.com/inference-gateway/operator/commit/849e6f5ca8099ebf8acfaa028dd55fe54ad51e6a))
* fix readme monitoring labels, configmap and status ([#256](https://github.com/inference-gateway/operator/issues/256)) ([31516bd](https://github.com/inference-gateway/operator/commit/31516bd2e6177627798414594235921f6b6d6ccc))
* fix removed and renamed CRD fields in docs ([#259](https://github.com/inference-gateway/operator/issues/259)) ([e81ea37](https://github.com/inference-gateway/operator/commit/e81ea37573fae449f608bb809ad0e61716e30986))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.278 -> 2.1.280 ([#249](https://github.com/inference-gateway/operator/issues/249)) ([8888466](https://github.com/inference-gateway/operator/commit/88884668bb09129c75777492c3bc6a8c39669754))
* **deps:** bump claude-code 2.1.280 -> 2.1.283 ([#264](https://github.com/inference-gateway/operator/issues/264)) ([68d42bb](https://github.com/inference-gateway/operator/commit/68d42bbd2bf98f642c7d5bd0be15c4296b945909))
* **deps:** bump claude-code 2.1.283 -> 2.1.285 ([#267](https://github.com/inference-gateway/operator/issues/267)) ([a940cb0](https://github.com/inference-gateway/operator/commit/a940cb0a3e9bc0c26fd8d10dbfee14ab91b4109a))
* **deps:** bump infer CLI v0.205.3 -> v0.208.0 ([#250](https://github.com/inference-gateway/operator/issues/250)) ([3bcf0b1](https://github.com/inference-gateway/operator/commit/3bcf0b175fa344da86fe84eb05903ca50753e774))
* **deps:** bump infer CLI v0.208.0 -> v0.218.0 ([#265](https://github.com/inference-gateway/operator/issues/265)) ([e08051d](https://github.com/inference-gateway/operator/commit/e08051d062437f47e2d635791001cc2c0aae7fd0))
* **deps:** bump infer CLI v0.218.0 -> v0.221.1 ([#266](https://github.com/inference-gateway/operator/issues/266)) ([a75538a](https://github.com/inference-gateway/operator/commit/a75538a000362c21145af7c0bed044f0273a2846))

## [0.26.0](https://github.com/inference-gateway/operator/compare/v0.25.1...v0.26.0) (2026-09-25)

### ✨ Features

* **gateway:** route RFC 9728 metadata and expose MCP_RESOURCE_URL ([#247](https://github.com/inference-gateway/operator/issues/247)) ([b439391](https://github.com/inference-gateway/operator/commit/b4393919f9cb41183dca4c2c7a55ff49b8ace984))
* **release:** pin operator image in tagged manifests ([#248](https://github.com/inference-gateway/operator/issues/248)) ([5d15513](https://github.com/inference-gateway/operator/commit/5d15513b80546b756a212f8a3de8fd84a98e8e38))

### ♻️ Improvements

* **ci:** migrate to goreleaser dockers_v2 ([#243](https://github.com/inference-gateway/operator/issues/243)) ([7c8ff61](https://github.com/inference-gateway/operator/commit/7c8ff61950b07ddd3350c873243410d76c2f9db9))

### 🐛 Bug Fixes

* **controller:** reconcile resources when namespace starts matching ([#237](https://github.com/inference-gateway/operator/issues/237)) ([93292f9](https://github.com/inference-gateway/operator/commit/93292f9b7e79c69dd95749087355c382210fd5bf))
* **gateway:** map guardrails failMode to closed/open ([#244](https://github.com/inference-gateway/operator/issues/244)) ([e71728e](https://github.com/inference-gateway/operator/commit/e71728e1409db45ddff7dd6351417c92147775ea))
* **release:** pin operator image in install.yaml asset ([#242](https://github.com/inference-gateway/operator/issues/242)) ([432c9bd](https://github.com/inference-gateway/operator/commit/432c9bd6b6b6e5cf7c34713852da0c3ec6c02659))

### 📚 Documentation

* **gateway:** document POST /mcp gating under MCP_EXPOSE ([#246](https://github.com/inference-gateway/operator/issues/246)) ([270874a](https://github.com/inference-gateway/operator/commit/270874a1449829d84bc3ef17ef71f1db09e1c76e))

## [0.25.1](https://github.com/inference-gateway/operator/compare/v0.25.0...v0.25.1) (2026-09-24)

### ♻️ Improvements

* **gateway:** render MCP_SERVERS as name=url aliases ([#236](https://github.com/inference-gateway/operator/issues/236)) ([3bfb7ac](https://github.com/inference-gateway/operator/commit/3bfb7ac39d53837370ef3e66a778d393af78e621))

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#232](https://github.com/inference-gateway/operator/issues/232)) ([4d2a583](https://github.com/inference-gateway/operator/commit/4d2a583f9252c72b9ee02d8f57de821cc5a2092c))
* **deps:** bump github.com/onsi/ginkgo/v2 in the gomod group ([#218](https://github.com/inference-gateway/operator/issues/218)) ([5eb52ff](https://github.com/inference-gateway/operator/commit/5eb52ff4b30ca6c1b3f89cea179852c25851eee8))
* **deps:** bump go.opentelemetry.io/otel/exporters/otlp/otlptrace ([#225](https://github.com/inference-gateway/operator/issues/225)) ([e681bae](https://github.com/inference-gateway/operator/commit/e681bae946a409f712d3fd55123b29ebad0ea21a))
* **deps:** bump go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc ([#227](https://github.com/inference-gateway/operator/issues/227)) ([5674492](https://github.com/inference-gateway/operator/commit/56744927f08e3325cd02fdba7e88a3417b14d3c3))
* **deps:** bump rancher/k3s from v1.36.4-k3s1 to v1.37.0-k3s1 in the docker group ([#228](https://github.com/inference-gateway/operator/issues/228)) ([343e738](https://github.com/inference-gateway/operator/commit/343e7381ebb690d0c10bb3b6d8df53aca72cf4c5))
* **deps:** bump rancher/k3s in the docker group ([#219](https://github.com/inference-gateway/operator/issues/219)) ([50089f7](https://github.com/inference-gateway/operator/commit/50089f74198742d6b01054386fd915271da81386))
* **deps:** bump the gomod group with 3 updates ([#229](https://github.com/inference-gateway/operator/issues/229)) ([e016a01](https://github.com/inference-gateway/operator/commit/e016a011458e07fbe92bf22a8701a1a739f0831d))

### 📚 Documentation

* Document pre-commit hook and coverage command in AGENTS.md ([#224](https://github.com/inference-gateway/operator/issues/224)) ([aebbec0](https://github.com/inference-gateway/operator/commit/aebbec05a4081cd7da01757c1bd555b235dd4eb8))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.245 -> 2.1.266 ([#220](https://github.com/inference-gateway/operator/issues/220)) ([09b15b8](https://github.com/inference-gateway/operator/commit/09b15b87b882d43980dd39310eee5bb95d58e6d3))
* **deps:** bump claude-code 2.1.266 -> 2.1.278 ([#230](https://github.com/inference-gateway/operator/issues/230)) ([114a61e](https://github.com/inference-gateway/operator/commit/114a61e7ce1216fb18f83cd891b13ca6bb6096c5))
* **deps:** bump infer CLI v0.183.0 -> v0.192.0 ([#221](https://github.com/inference-gateway/operator/issues/221)) ([5186c52](https://github.com/inference-gateway/operator/commit/5186c528405905b302bfd8f0c9e3abee66df85e7))
* **deps:** bump infer CLI v0.192.0 -> v0.205.3 ([#231](https://github.com/inference-gateway/operator/issues/231)) ([099c939](https://github.com/inference-gateway/operator/commit/099c939f1069c8b7acf7a1c3a1ec69baac310914))
* **lint:** enforce Go import grouping and named imports ([#223](https://github.com/inference-gateway/operator/issues/223)) ([7ae0d6d](https://github.com/inference-gateway/operator/commit/7ae0d6d4268c886f8ef367944ba02012138bc5f9))

## [0.25.0](https://github.com/inference-gateway/operator/compare/v0.24.3...v0.25.0) (2026-09-11)

### ✨ Features

* **gateway:** add spec.auth.oidc.audiences rendered to AUTH_OIDC_AUDIENCE ([#217](https://github.com/inference-gateway/operator/issues/217)) ([01f7dec](https://github.com/inference-gateway/operator/commit/01f7dec417a3f7a71aa950c2bd3666648c7d72ce)), closes [#216](https://github.com/inference-gateway/operator/issues/216)

### 👷 CI

* **deps:** bump google.golang.org/grpc from 1.82.1 to 1.83.1 ([#209](https://github.com/inference-gateway/operator/issues/209)) ([8e3711a](https://github.com/inference-gateway/operator/commit/8e3711a3597cdae80caf0c3c2fbd3f27d5482933))
* **deps:** bump google.golang.org/grpc from 1.83.1 to 1.83.2 ([#215](https://github.com/inference-gateway/operator/issues/215)) ([b3c78bb](https://github.com/inference-gateway/operator/commit/b3c78bb842cf938763a8b1f29745839aacce98f8))
* **deps:** bump the gomod group with 2 updates ([#214](https://github.com/inference-gateway/operator/issues/214)) ([5f03f10](https://github.com/inference-gateway/operator/commit/5f03f10a22b038441bcacd75f613a0c1b5697288))
* **deps:** bump the gomod group with 3 updates ([#208](https://github.com/inference-gateway/operator/issues/208)) ([03aa829](https://github.com/inference-gateway/operator/commit/03aa829434b18ba4d0af19565d809427fb24fc15))

### 📚 Documentation

* Condense AGENTS.md into concise agent instructions ([#207](https://github.com/inference-gateway/operator/issues/207)) ([12bc01b](https://github.com/inference-gateway/operator/commit/12bc01bda4cbfa2213e0e71a4f5511dba85776db))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.238 -> 2.1.245 ([#210](https://github.com/inference-gateway/operator/issues/210)) ([dc6b3a9](https://github.com/inference-gateway/operator/commit/dc6b3a99e0bf08d05e840537ccdb2f5c32f2d750))
* **deps:** bump go toolchain to 1.26.7 and pin explicitly ([#212](https://github.com/inference-gateway/operator/issues/212)) ([6345c09](https://github.com/inference-gateway/operator/commit/6345c090d330fa0b16ec8dc5c6508ce47f3c965a))

## [0.24.3](https://github.com/inference-gateway/operator/compare/v0.24.2...v0.24.3) (2026-08-29)

### 🐛 Bug Fixes

* **gateway:** Correct A2A_TELEMETRY_ENABLED env var name in TelemetrySpec doc ([#206](https://github.com/inference-gateway/operator/issues/206)) ([3107d28](https://github.com/inference-gateway/operator/commit/3107d28a32b9f57d12b74ee164107beeb40e89cc))

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#204](https://github.com/inference-gateway/operator/issues/204)) ([3014ff7](https://github.com/inference-gateway/operator/commit/3014ff7decc071b39b5a7d3e4ea04748c0824872))
* **deps:** bump github.com/onsi/ginkgo/v2 in the gomod group ([#201](https://github.com/inference-gateway/operator/issues/201)) ([1de2c99](https://github.com/inference-gateway/operator/commit/1de2c9909b43a96bfd654b8c4bf6045dd29bae1a))
* **deps:** bump the gomod group with 3 updates ([#202](https://github.com/inference-gateway/operator/issues/202)) ([b28b710](https://github.com/inference-gateway/operator/commit/b28b710bb540d0f2df0861ebbab3552af0483474))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.201 -> 2.1.238 ([#203](https://github.com/inference-gateway/operator/issues/203)) ([24badaf](https://github.com/inference-gateway/operator/commit/24badaf474d5651d49d8cf8d96df8a8426541ee7))
* **deps:** bump infer CLI v0.155.0 -> v0.164.0 ([#200](https://github.com/inference-gateway/operator/issues/200)) ([fae5b92](https://github.com/inference-gateway/operator/commit/fae5b925fd1daa9c3d929d4fcb717c9880454365))
* **deps:** bump infer CLI v0.164.0 -> v0.183.0 ([#205](https://github.com/inference-gateway/operator/issues/205)) ([454e9d3](https://github.com/inference-gateway/operator/commit/454e9d343e94edb9c80df19459a0d9713ac8b35c))

## [0.24.2](https://github.com/inference-gateway/operator/compare/v0.24.1...v0.24.2) (2026-08-03)

### 👷 CI

* **deps:** bump docker/login-action in the github-actions group ([#199](https://github.com/inference-gateway/operator/issues/199)) ([626a4db](https://github.com/inference-gateway/operator/commit/626a4dbc3883687ebba4768694f8d143a7aadc9b))

## [0.24.1](https://github.com/inference-gateway/operator/compare/v0.24.0...v0.24.1) (2026-08-01)

### ♻️ Improvements

* **agent:** rename MCPClientSpec.Enable to Enabled for consistency ([#198](https://github.com/inference-gateway/operator/issues/198)) ([e80289e](https://github.com/inference-gateway/operator/commit/e80289e8eab3f7e06b7d534110f829a712ab7b76))

## [0.24.0](https://github.com/inference-gateway/operator/compare/v0.23.0...v0.24.0) (2026-08-01)

### ✨ Features

* **orchestrator:** expose OTLP receiver via CRD instead of hand-written Service ([#193](https://github.com/inference-gateway/operator/issues/193)) ([a06cfee](https://github.com/inference-gateway/operator/commit/a06cfeeb67012c5b5950009e286d8a1ddd4d5fb6)), closes [#192](https://github.com/inference-gateway/operator/issues/192)

### ♻️ Improvements

* **agent:** rename ADK env vars from _ENABLE to _ENABLED ([#197](https://github.com/inference-gateway/operator/issues/197)) ([1e748ad](https://github.com/inference-gateway/operator/commit/1e748ad14fd1df35938cd46973e60d98eefa9d03))

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#195](https://github.com/inference-gateway/operator/issues/195)) ([5fd493c](https://github.com/inference-gateway/operator/commit/5fd493c871e343a581ca76086a65652420849d15))
* **claude:** centralize claude.yml via reusable workflow ([#196](https://github.com/inference-gateway/operator/issues/196)) ([ab488df](https://github.com/inference-gateway/operator/commit/ab488dfc6474320e3232759c7e34a6d4b51f8cfe))

### 🔧 Miscellaneous

* **deps:** bump infer CLI v0.153.1 -> v0.155.0 ([#194](https://github.com/inference-gateway/operator/issues/194)) ([922cb8d](https://github.com/inference-gateway/operator/commit/922cb8d16f7f24dcc44ae68229068086195f7633))

## [0.23.0](https://github.com/inference-gateway/operator/compare/v0.22.0...v0.23.0) (2026-07-29)

### ✨ Features

* **gateway:** add mcp toolMode surfacing MCP_TOOL_MODE ([#191](https://github.com/inference-gateway/operator/issues/191)) ([18a334b](https://github.com/inference-gateway/operator/commit/18a334bd264ef12fde58e8d50e46fb006fbfda67))

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#190](https://github.com/inference-gateway/operator/issues/190)) ([e7937e2](https://github.com/inference-gateway/operator/commit/e7937e226751c82276686e2197fb26004e59638a))

## [0.22.0](https://github.com/inference-gateway/operator/compare/v0.21.0...v0.22.0) (2026-07-28)

### ⚠ BREAKING CHANGES

* **gateway:** the gateway no longer recognizes the old _ENABLE suffix.

  Renamed env vars:

  - TELEMETRY_ENABLE -> TELEMETRY_ENABLED

  - AUTH_ENABLE -> AUTH_ENABLED

  - TELEMETRY_TRACING_ENABLE -> TELEMETRY_TRACING_ENABLED

  - MCP_ENABLE -> MCP_ENABLED

  Updated gateway_controller.go, gateway_controller_test.go, and e2e_test.go.

### ✨ Features

* **gateway:** add GuardrailsSpec to GatewaySpec for OPA/Rego policy enforcement ([#188](https://github.com/inference-gateway/operator/issues/188)) ([40c6406](https://github.com/inference-gateway/operator/commit/40c64069ed61070cafae00d465c06bdfaeb5c734)), references [#4](https://github.com/inference-gateway/operator/issues/4)

### ♻️ Improvements

* **gateway:** rename _ENABLE env vars to _ENABLED (schemas v0.15.3) ([#189](https://github.com/inference-gateway/operator/issues/189)) ([872c496](https://github.com/inference-gateway/operator/commit/872c49617ac31129aaf6909b67d626d2e5efc05e)), closes [#187](https://github.com/inference-gateway/operator/issues/187)

### 🐛 Bug Fixes

* **ci:** update maintainer app ID to client ID in workflows and documentation ([f3ac8d1](https://github.com/inference-gateway/operator/commit/f3ac8d1cfb08007a884aee04bf76caf2b985765f))

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#178](https://github.com/inference-gateway/operator/issues/178)) ([050d7ee](https://github.com/inference-gateway/operator/commit/050d7ee31c4ab8c04b7a9c8884ed4a9358ac408a))
* **claude:** centralize claude.yml via reusable workflow ([#180](https://github.com/inference-gateway/operator/issues/180)) ([6f715e5](https://github.com/inference-gateway/operator/commit/6f715e51f51f13b8d7ee0c3c3f088d5ca3b9aa70))
* **claude:** centralize claude.yml via reusable workflow ([#185](https://github.com/inference-gateway/operator/issues/185)) ([8b58ea8](https://github.com/inference-gateway/operator/commit/8b58ea8f77a6ec4978a848997f85979e0c40584d))
* **deps:** bump github.com/google/cel-go from 0.26.0 to 0.29.0 ([#183](https://github.com/inference-gateway/operator/issues/183)) ([ffd366d](https://github.com/inference-gateway/operator/commit/ffd366d4959470a0cb8969e51e08ed1daaa745a9))
* **deps:** bump google.golang.org/grpc from 1.79.3 to 1.82.1 ([#179](https://github.com/inference-gateway/operator/issues/179)) ([b3df4b5](https://github.com/inference-gateway/operator/commit/b3df4b590c477dbba9c71b7a82dea51245133faf))
* **deps:** bump the github-actions group with 2 updates ([#181](https://github.com/inference-gateway/operator/issues/181)) ([fa56908](https://github.com/inference-gateway/operator/commit/fa5690894161323d17f1a6740c1ca3c64a5e4d25))
* **deps:** bump the gomod group with 3 updates ([#182](https://github.com/inference-gateway/operator/issues/182)) ([eec7ea0](https://github.com/inference-gateway/operator/commit/eec7ea0310eabddb2cc0fa250842e74a83d52974))

### 🔧 Miscellaneous

* **deps:** bump infer CLI v0.147.1 -> v0.153.1 ([#184](https://github.com/inference-gateway/operator/issues/184)) ([0765180](https://github.com/inference-gateway/operator/commit/07651801544f0df0c838585d57618a669ee42195))

## [0.21.0](https://github.com/inference-gateway/operator/compare/v0.20.0...v0.21.0) (2026-07-23)

### ✨ Features

* **agent:** surface ADK MCP client config as A2A_MCP_* ([#172](https://github.com/inference-gateway/operator/issues/172)) ([fbab300](https://github.com/inference-gateway/operator/commit/fbab300161adbf4b4dd3db92748e1253f21b888d)), closes [#171](https://github.com/inference-gateway/operator/issues/171)
* **gateway:** add round-robin model routing config ([#176](https://github.com/inference-gateway/operator/issues/176)) ([062f48a](https://github.com/inference-gateway/operator/commit/062f48a18a85fb108c788b865964f061b44fc052)), closes [#175](https://github.com/inference-gateway/operator/issues/175)

### 🐛 Bug Fixes

* **gateway:** emit TELEMETRY_TRACING_* env vars ([#170](https://github.com/inference-gateway/operator/issues/170)) ([691e3a5](https://github.com/inference-gateway/operator/commit/691e3a51184319be5852cfa6bb300ee95810343e))

### 📚 Documentation

* document shared provider list in AGENTS.md ([#174](https://github.com/inference-gateway/operator/issues/174)) ([1533f59](https://github.com/inference-gateway/operator/commit/1533f597710114b1d64e32f3150fbb23a553bafb))

### 🔧 Miscellaneous

* add skills for both claude and regular agents ([9f3bdf4](https://github.com/inference-gateway/operator/commit/9f3bdf498dbf9ea24be62f86ed32549de19fce48))

## [0.20.0](https://github.com/inference-gateway/operator/compare/v0.19.1...v0.20.0) (2026-07-22)

### ✨ Features

* add GPU CRD to lease cloud GPU runtimes via a provider interface ([#164](https://github.com/inference-gateway/operator/issues/164)) ([3e582f1](https://github.com/inference-gateway/operator/commit/3e582f11bb277bfdcc04d63f198c90d4777feca9))

### 🐛 Bug Fixes

* **gateway:** Map telemetry.traces.exporter.otlp to TRACING_OTLP_ENDPOINT env vars ([#169](https://github.com/inference-gateway/operator/issues/169)) ([7ddf4a8](https://github.com/inference-gateway/operator/commit/7ddf4a83f30414976fcbe0d991d1bcdea5508eb7))

### 👷 CI

* **deps:** bump sigs.k8s.io/gateway-api in the gomod group ([#165](https://github.com/inference-gateway/operator/issues/165)) ([9f55bd8](https://github.com/inference-gateway/operator/commit/9f55bd8031ec474ffd28c7ed0dc3ff1877ce6697))
* **deps:** bump the github-actions group with 2 updates ([#166](https://github.com/inference-gateway/operator/issues/166)) ([26c8846](https://github.com/inference-gateway/operator/commit/26c8846bfe5bbdea3bc1cff8a66d54021520d341))

## [0.19.1](https://github.com/inference-gateway/operator/compare/v0.19.0...v0.19.1) (2026-07-19)

### 🐛 Bug Fixes

* **ci:** attach release manifests via semantic-release assets ([#162](https://github.com/inference-gateway/operator/issues/162)) ([9e95459](https://github.com/inference-gateway/operator/commit/9e9545987ae43cdb383140f3f5a2da7f12f52b93))

## [0.19.0](https://github.com/inference-gateway/operator/compare/v0.18.0...v0.19.0) (2026-07-19)

### ✨ Features

* add llamacpp provider support ([#161](https://github.com/inference-gateway/operator/issues/161)) ([732158d](https://github.com/inference-gateway/operator/commit/732158d68dff785d9037cc0318b8f692b66e8efd))

## [0.18.0](https://github.com/inference-gateway/operator/compare/v0.17.1...v0.18.0) (2026-07-17)

### ✨ Features

* **orchestrator:** add OTel-aligned telemetry support to Orchestrator CRD ([#157](https://github.com/inference-gateway/operator/issues/157)) ([e06484e](https://github.com/inference-gateway/operator/commit/e06484edde2323718c3357975331cc21b074e207))
* support OTel-aligned telemetry exporters in Agent CRD ([#154](https://github.com/inference-gateway/operator/issues/154)) ([f28d85c](https://github.com/inference-gateway/operator/commit/f28d85c963960dddfdb7e8f7b91b2b931fe05201)), closes [#153](https://github.com/inference-gateway/operator/issues/153)

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#151](https://github.com/inference-gateway/operator/issues/151)) ([8cb48d5](https://github.com/inference-gateway/operator/commit/8cb48d5a224e22b998b93f4a85d98d0520cb375f))
* **deps:** bump golang.org/x/crypto ([#145](https://github.com/inference-gateway/operator/issues/145)) ([0a0172f](https://github.com/inference-gateway/operator/commit/0a0172fd14da8150eb7d82240cddb27ecd113ef5))
* **deps:** bump golang.org/x/crypto ([#146](https://github.com/inference-gateway/operator/issues/146)) ([4eb7a02](https://github.com/inference-gateway/operator/commit/4eb7a028a22e24433be97287cdbf176ed6c481f4))
* **infer:** centralize infer.yml via reusable workflow ([#148](https://github.com/inference-gateway/operator/issues/148)) ([9610fde](https://github.com/inference-gateway/operator/commit/9610fde21ccc7b6026e450d7ce08064c5c94f4b3))
* **infer:** centralize infer.yml via reusable workflow ([#149](https://github.com/inference-gateway/operator/issues/149)) ([7e2584e](https://github.com/inference-gateway/operator/commit/7e2584e78f1f0b87156753fcedf639129aa88386))
* install prettier in infer/claude agent runs ([#158](https://github.com/inference-gateway/operator/issues/158)) ([18b11b4](https://github.com/inference-gateway/operator/commit/18b11b46fde2829fe35e003208fe31a30d0bfff9)), references [inference-gateway/.github#111](https://github.com/inference-gateway/.github/issues/111)

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.197 -> 2.1.201 ([#141](https://github.com/inference-gateway/operator/issues/141)) ([8fe274a](https://github.com/inference-gateway/operator/commit/8fe274a955e0a6c4a4b11f8d0ebe0e076093019a))
* **deps:** bump claude-code-action v1.0.165 -> v1.0.169 ([#150](https://github.com/inference-gateway/operator/issues/150)) ([0383d9c](https://github.com/inference-gateway/operator/commit/0383d9c5adcecf0f84b8b7a47fa667fe55e295c7))
* **deps:** bump infer CLI v0.130.1 -> v0.133.0, infer-action v0.24.0 -> v0.26.0 ([#142](https://github.com/inference-gateway/operator/issues/142)) ([1d8fe37](https://github.com/inference-gateway/operator/commit/1d8fe37c3ade1c7cf6862b1f3fe8658261d4e30c))
* **deps:** bump infer CLI v0.133.0 -> v0.133.1, infer-action v0.26.0 -> v0.27.1 ([#143](https://github.com/inference-gateway/operator/issues/143)) ([5391d03](https://github.com/inference-gateway/operator/commit/5391d038bdbe04c7d0cb6ee6a8b7d215fcdec55b))
* **deps:** bump infer CLI v0.133.1 -> v0.137.0, infer-action v0.27.1 -> v0.29.0 ([#144](https://github.com/inference-gateway/operator/issues/144)) ([1310de1](https://github.com/inference-gateway/operator/commit/1310de188a9d25fdb5929154cf7f701f99dfc5ec))
* **deps:** bump infer CLI v0.137.0 -> v0.138.0, infer-action v0.29.0 -> v0.30.1 ([#147](https://github.com/inference-gateway/operator/issues/147)) ([791b64e](https://github.com/inference-gateway/operator/commit/791b64e58ec4ed9e02541d4cced9c770af9ba5ec))
* **deps:** bump infer CLI v0.138.0 -> v0.141.0 ([#152](https://github.com/inference-gateway/operator/issues/152)) ([8e2fb44](https://github.com/inference-gateway/operator/commit/8e2fb448d0885ec04ace98168ea05db53f388b32))
* **deps:** bump infer CLI v0.141.0 -> v0.147.1 ([#159](https://github.com/inference-gateway/operator/issues/159)) ([4b74a9f](https://github.com/inference-gateway/operator/commit/4b74a9f2e56f01954936feadc1bafd6c3b3948f0))
* **release:** update GitHub App credentials to use RELEASER_APP_ID and RELEASER_APP_PRIVATE_KEY ([936dfc6](https://github.com/inference-gateway/operator/commit/936dfc6df42b1c5eb373d1c9acf927e4844c6e00))

## [0.17.1](https://github.com/inference-gateway/operator/compare/v0.17.0...v0.17.1) (2026-07-06)

### 🐛 Bug Fixes

* **ci:** release notes are not being generated ([ea74fc0](https://github.com/inference-gateway/operator/commit/ea74fc074fbcd1de935df35dc62af4b9b6f418df))

### 👷 CI

* **deps:** bump sigs.k8s.io/gateway-api in the gomod group ([#139](https://github.com/inference-gateway/operator/issues/139)) ([90c5b9e](https://github.com/inference-gateway/operator/commit/90c5b9eea20185ba3d737377bbb032b03a672dc0))
* **deps:** bump the github-actions group with 6 updates ([#140](https://github.com/inference-gateway/operator/issues/140)) ([2acc187](https://github.com/inference-gateway/operator/commit/2acc1879591456437c2202e8b2968fe96b399ab8))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.177 -> 2.1.197, claude-code-action v1.0.155 -> v1.0.165 ([#138](https://github.com/inference-gateway/operator/issues/138)) ([0d848e5](https://github.com/inference-gateway/operator/commit/0d848e52cde00fb334a045134784cfc901f2b1e4))

## [0.17.0](https://github.com/inference-gateway/operator/compare/v0.16.3...v0.17.0) (2026-07-05)

## [0.16.3](https://github.com/inference-gateway/operator/compare/v0.16.2...v0.16.3) (2026-05-25)

### 👷 CI

* **claude:** Add maintainer skill ([ae34e22](https://github.com/inference-gateway/operator/commit/ae34e22132f54ff5486ae402dd76563fd611a210))
* **deps:** Bump anthropics/claude-code-action  v1.0.131 -> v1.0.133 ([dce81a2](https://github.com/inference-gateway/operator/commit/dce81a279c99a3ecc027e6b2c9adb644ce7160e3))
* **deps:** Bump the github-actions group with 2 updates ([#77](https://github.com/inference-gateway/operator/issues/77)) ([4047604](https://github.com/inference-gateway/operator/commit/404760414e49a60b153df38ab6782aea23d825d7))
* **deps:** Update Claude Code Action to version 1.0.131 ([dd25be1](https://github.com/inference-gateway/operator/commit/dd25be1c424ab9e55ea90c31e778288af0a4ef0c))

### 🔧 Miscellaneous

* **deps:** Bump dev dependecies to latest ([add8210](https://github.com/inference-gateway/operator/commit/add8210b1be0e2875a6e30a7bce7b5166d24d098))
* **deps:** Bump dev dependencies ([7954ec8](https://github.com/inference-gateway/operator/commit/7954ec808ef628eb4577b3a9d17e676291f9fed9))
* **deps:** Bump prettier to version 3.8.3 ([864dd49](https://github.com/inference-gateway/operator/commit/864dd499467663f0a762182664581e3032ea5ac9))
* **flox:** Bump dev dependecies to latest ([7e08dfc](https://github.com/inference-gateway/operator/commit/7e08dfceb9267c38c009824fbb5b5cc0b133fa3e))
* **license:** Update license to Apache 2.0 ([5d58997](https://github.com/inference-gateway/operator/commit/5d589976aaed157a4bf9f812c12f7b304d745be3))
* Replace em dashes with normal dashes ([1fbb15a](https://github.com/inference-gateway/operator/commit/1fbb15a369eef9801647c05c6961d497f50ed475))
* Update license template ([dc08e56](https://github.com/inference-gateway/operator/commit/dc08e564514f211c77d8f871fbbf4ca45d99e458))

## [0.16.2](https://github.com/inference-gateway/operator/compare/v0.16.1...v0.16.2) (2026-05-22)

### 👷 CI

* **claude:** Simplify conditions for triggering Claude Code actions ([95db957](https://github.com/inference-gateway/operator/commit/95db957070909584a300ca38c13b2f8b209f3b2e))
* **deps:** Update claude-code-action to version 1.0.130 ([f397353](https://github.com/inference-gateway/operator/commit/f39735328bbaa4a263e29ed09976443cc4c270eb))

### 📚 Documentation

* **release:** Add operator installation instructions to release notes ([#74](https://github.com/inference-gateway/operator/issues/74)) ([5fd1d3e](https://github.com/inference-gateway/operator/commit/5fd1d3ef97b0aaeaa5b328ee138d73b8ccc8c8d5)), closes [#73](https://github.com/inference-gateway/operator/issues/73)

### 🔧 Miscellaneous

* **dependabot:** Add ignore rule for golang versions >=1.26.3 ([987149f](https://github.com/inference-gateway/operator/commit/987149fd8fa5154bf88c6ad14b0825da28c6cbbf))
* **dependabot:** Update golang and ubuntu version ignore rules in dependabot configuration ([bbd4df6](https://github.com/inference-gateway/operator/commit/bbd4df61d756180072c70857ee59879d3711550f))
* **deps:** Bump anthropics/claude-code-action ([#72](https://github.com/inference-gateway/operator/issues/72)) ([1865a45](https://github.com/inference-gateway/operator/commit/1865a45d939d1fe9ab05cc95a2126eea6afcc102))
* **deps:** Bump sigs.k8s.io/gateway-api from 1.2.1 to 1.5.1 in the gomod group ([#71](https://github.com/inference-gateway/operator/issues/71)) ([e4dac43](https://github.com/inference-gateway/operator/commit/e4dac4322f441de1a56fb0b7b427ea540a0e0511))
* **deps:** Update claude-code version to 2.1.141 and infer.flake to v0.109.11 ([365c104](https://github.com/inference-gateway/operator/commit/365c104ff2e8b9fe15577ebf5ef850513877d35a))

## [0.16.1](https://github.com/inference-gateway/operator/compare/v0.16.0...v0.16.1) (2026-05-21)

### ♻️ Improvements

* **examples:** Rename mcp-memory-server binary to mcp-server ([1bb090f](https://github.com/inference-gateway/operator/commit/1bb090f07e550af9e06ba69e2d9a0b86bfa60e01))

### 🐛 Bug Fixes

* **agent:** Populate status.card so kubectl get agents renders metadata ([#70](https://github.com/inference-gateway/operator/issues/70)) ([87fa392](https://github.com/inference-gateway/operator/commit/87fa392ed58c7217569983fb7d06d4ba9435a8b3))
* **mcp:** Create the MCP config properly as described in the cli repo ([1ba2e52](https://github.com/inference-gateway/operator/commit/1ba2e5257d040a3905dccae9100a1fec74defbc4))

## [0.16.0](https://github.com/inference-gateway/operator/compare/v0.15.0...v0.16.0) (2026-05-21)

### ✨ Features

* **mcp:** Add label-selector service discovery for MCP servers ([#62](https://github.com/inference-gateway/operator/issues/62)) ([e5eddda](https://github.com/inference-gateway/operator/commit/e5eddda01ca9343e1b43b7b0d5ef412675c346b7))

### ♻️ Improvements

* **examples:** Replace broken MCP image with in-tree Go server ([#65](https://github.com/inference-gateway/operator/issues/65)) ([60bedd0](https://github.com/inference-gateway/operator/commit/60bedd01ee9427a764d5ccfebccc32b385d44f4d)), closes [#63](https://github.com/inference-gateway/operator/issues/63)
* **gateway:** Migrate routing from Ingress to Gateway API ([#60](https://github.com/inference-gateway/operator/issues/60)) ([2fcaa0c](https://github.com/inference-gateway/operator/commit/2fcaa0c356eb8e0c2cd649796fc5075329a6530b))

### 🔧 Miscellaneous

* **deps:** Use explicit go version ([0f6db1c](https://github.com/inference-gateway/operator/commit/0f6db1c3b49226ab6f298fba6dd90562b088e115))
* **examples-deps:** Bump the go_modules group across 1 directory with 3 updates ([#66](https://github.com/inference-gateway/operator/issues/66)) ([e2a4d3d](https://github.com/inference-gateway/operator/commit/e2a4d3dafe38a5531ceccc1f212f2a5fd4e7e38c))
* **examples-deps:** Bump the go_modules group across 1 directory with 3 updates ([#68](https://github.com/inference-gateway/operator/issues/68)) ([017fd99](https://github.com/inference-gateway/operator/commit/017fd99c7f18fecc7a91a3523abd7ca389ad1ac5))
* **examples-deps:** Bump the go_modules group across 1 directory with 7 updates ([#64](https://github.com/inference-gateway/operator/issues/64)) ([6aeb13d](https://github.com/inference-gateway/operator/commit/6aeb13d8b70f50c4dede908459e0696f1fd5e48f))
* **examples-deps:** Bump the go_modules group across 1 directory with 7 updates ([#67](https://github.com/inference-gateway/operator/issues/67)) ([7889588](https://github.com/inference-gateway/operator/commit/788958808e433859f9d131ac9feee94eec77934d))
* Update k3s image version and add Envoy Gateway installation tasks ([a61aa2a](https://github.com/inference-gateway/operator/commit/a61aa2acb2737468d77bf2ea269947e481f28110))

## [0.15.0](https://github.com/inference-gateway/operator/compare/v0.14.2...v0.15.0) (2026-05-20)

### ✨ Features

* **agent:** Support resource requests/limits on Agent CRD ([#59](https://github.com/inference-gateway/operator/issues/59)) ([fbc9b12](https://github.com/inference-gateway/operator/commit/fbc9b12e955d470cc160eeb2ddd46cad2f664064)), closes [#58](https://github.com/inference-gateway/operator/issues/58)

### ♻️ Improvements

* Remove devcontainer environment ([f03d7f9](https://github.com/inference-gateway/operator/commit/f03d7f947db271d9425f2926086aac7a9c2b7ef2))
* Remove old copilot-instructions.md file ([9c9c28e](https://github.com/inference-gateway/operator/commit/9c9c28e60b3eabe8c6feea78424a0fe66a5627fc))

### 👷 CI

* **dependabot:** Add dependabot to help with dependecies upgrades ([6a714ab](https://github.com/inference-gateway/operator/commit/6a714ab6ce39af29875ac060c50b521ed92b6917))
* **deps:** Bump the github-actions group with 3 updates ([#55](https://github.com/inference-gateway/operator/issues/55)) ([7f3f8f1](https://github.com/inference-gateway/operator/commit/7f3f8f160572b523da3d0cd63a936a34b7460978))
* **deps:** Update workflow actions to use official GitHub actions for task and golangci-lint installation ([239816c](https://github.com/inference-gateway/operator/commit/239816c44c02314c10079da916d10aa3cb7d7121))
* Enable display report for Claude Code action ([88448df](https://github.com/inference-gateway/operator/commit/88448df867688e7eb4319136fb973f789bfef14f))

### 🔧 Miscellaneous

* Add CODEOWNERS ([636f738](https://github.com/inference-gateway/operator/commit/636f7389ac9a1225833fc9f6c7bf2198f698c12a))
* Add flox lock file ([1928cab](https://github.com/inference-gateway/operator/commit/1928cab3b66c90f2802d4bdc2622587cd95fa750))
* **deps:** Bump dev dependecies to latest ([26dcd23](https://github.com/inference-gateway/operator/commit/26dcd23f9231314ca15d2e8c46524dd17d586be0))
* **deps:** Bump golang to version 1.26.2 ([8a64a4f](https://github.com/inference-gateway/operator/commit/8a64a4f715f54f0950639f7f3336695d6201e91c))
* **dev-deps:** Add infer to flox environment ([05ca18a](https://github.com/inference-gateway/operator/commit/05ca18a676350af2faf594abcc880ce0d4b5808e))
* Fix TASK_VERSION format in CI workflow ([4dfd466](https://github.com/inference-gateway/operator/commit/4dfd4661433e7a1fc2c1d6c2393e7a380fce4529))
* Remove outdated issue templates for bug reports, feature requests, and refactor requests ([dcab50a](https://github.com/inference-gateway/operator/commit/dcab50a54a96c9d19deb150dca7a484d5681e745))

### 🔨 Miscellaneous

* **deps:** Bump anthropics/claude-code-action ([#57](https://github.com/inference-gateway/operator/issues/57)) ([08c0aa0](https://github.com/inference-gateway/operator/commit/08c0aa04bd4ef9a22df9c1dbf4b35dee2ae8ee01))
* **deps:** Bump the gomod group with 2 updates ([#56](https://github.com/inference-gateway/operator/issues/56)) ([2ca47a2](https://github.com/inference-gateway/operator/commit/2ca47a23f21922f1fca93caf9a183c41043f41a8))
* **deps:** Bump the gomod group with 6 updates ([#54](https://github.com/inference-gateway/operator/issues/54)) ([5b76864](https://github.com/inference-gateway/operator/commit/5b76864dc8dfc777c5ea42be477e0ce444fe4a03))

## [0.14.2](https://github.com/inference-gateway/operator/compare/v0.14.1...v0.14.2) (2026-05-07)

### 🐛 Bug Fixes

* **ci:** Update golangci-lint installation script and version to v2.12.2 ([4386e83](https://github.com/inference-gateway/operator/commit/4386e83a4164d3b0c420dfbabcb665269bfc9131))
* **workflow:** Update Claude Code action to v1.0.114 and refine system prompt ([fb13700](https://github.com/inference-gateway/operator/commit/fb13700d59162702d053794c8a3fd60c155344d0))

### 👷 CI

* Bump actions/create-github-app-token to latest ([ee5d483](https://github.com/inference-gateway/operator/commit/ee5d4835e4cd2f4128328be2fd04573793b4e6b8))
* **deps:** Bump golangci-lint to latest ([c3ad612](https://github.com/inference-gateway/operator/commit/c3ad612bbf271255303be56a52773507c2f81a3c))

## [0.14.1](https://github.com/inference-gateway/operator/compare/v0.14.0...v0.14.1) (2026-04-29)

### ♻️ Improvements

* **examples:** Add Redis storage backend for persistent conversations ([#53](https://github.com/inference-gateway/operator/issues/53)) ([3496ff9](https://github.com/inference-gateway/operator/commit/3496ff9dbcd859b774b660da629ae55c58b2129e))

## [0.14.0](https://github.com/inference-gateway/operator/compare/v0.13.0...v0.14.0) (2026-04-29)

### ✨ Features

* **orchestrator:** Add Kubernetes service discovery of A2A Agents ([#51](https://github.com/inference-gateway/operator/issues/51)) ([c1d9c09](https://github.com/inference-gateway/operator/commit/c1d9c09642290a4c7990b198eb393c0da21f5103)), closes [#49](https://github.com/inference-gateway/operator/issues/49)

### ♻️ Improvements

* **agent:** Simplify Agent CRD with sane defaults and A2A_AGENT_CLIENT_* env vars ([#50](https://github.com/inference-gateway/operator/issues/50)) ([efafae9](https://github.com/inference-gateway/operator/commit/efafae90cc47c95df9f7ff3578c2fa3fd9d244b0)), closes [#44](https://github.com/inference-gateway/operator/issues/44)
* **examples:** Reorganize examples into dedicated directories with READMEs ([#48](https://github.com/inference-gateway/operator/issues/48)) ([53a67f6](https://github.com/inference-gateway/operator/commit/53a67f60c53850b6300b3c5bc1890b412da0a0bb)), closes [#45](https://github.com/inference-gateway/operator/issues/45)
* **gateway:** Remove deprecated A2A wiring from Gateway controller and CRD ([#47](https://github.com/inference-gateway/operator/issues/47)) ([82449a2](https://github.com/inference-gateway/operator/commit/82449a23796c0a4c68c16f7b6eda3c8ee1128ca9)), closes [#46](https://github.com/inference-gateway/operator/issues/46)

## [0.13.0](https://github.com/inference-gateway/operator/compare/v0.12.4...v0.13.0) (2026-04-29)

### ✨ Features

* Implement Orchestrator custom resource for chat platform integrations ([#43](https://github.com/inference-gateway/operator/issues/43)) ([9f1877d](https://github.com/inference-gateway/operator/commit/9f1877d009d3765bd461ead9b10abea4d82d7b18))

### 📚 Documentation

* Bump the operator version to latest ([cb6eb40](https://github.com/inference-gateway/operator/commit/cb6eb40376d0ca78bcf4c52e6bde5cdd0e2b3826))
* Reference the usage of go 1.26+ ([6440ec5](https://github.com/inference-gateway/operator/commit/6440ec53ef5630627239d35df10b7b33a2b72896))

## [0.12.4](https://github.com/inference-gateway/operator/compare/v0.12.3...v0.12.4) (2026-04-26)

### 👷 CI

* **deps:** Bump docker buildx action to v4 ([ccc2d3d](https://github.com/inference-gateway/operator/commit/ccc2d3d390a62ecdbf2bfba9115680e710afd198))
* **deps:** Bump goreleaser to version 2.15.2 ([be720da](https://github.com/inference-gateway/operator/commit/be720da43875149a781acd22c872d24a60f22a81))
* **fix:** Bump cosign-installer to version 4.1.1 ([e3b8a69](https://github.com/inference-gateway/operator/commit/e3b8a6940096cf58b94d5cfe1f9165205aec6bad))

## [0.12.3](https://github.com/inference-gateway/operator/compare/v0.12.2...v0.12.3) (2026-04-26)

### 🐛 Bug Fixes

* Add version prefix ([ee9e4c0](https://github.com/inference-gateway/operator/commit/ee9e4c0cfd545c80889529230e2ba69947e85f93))

## [0.12.2](https://github.com/inference-gateway/operator/compare/v0.12.1...v0.12.2) (2026-04-26)

### 👷 CI

* Bump all actions to their latest ([7673221](https://github.com/inference-gateway/operator/commit/76732216fa87cb67fe8275e0f55241e55a6bf28e))

### 📚 Documentation

* Add Flox environment as recommended dev setup, refresh versions ([183a5f5](https://github.com/inference-gateway/operator/commit/183a5f5f4383c7635a188ea18eca9f5bfbeb9803))

### 🔨 Miscellaneous

* **deps:** Bump aquasecurity/trivy-action ([#38](https://github.com/inference-gateway/operator/issues/38)) ([4f47ce1](https://github.com/inference-gateway/operator/commit/4f47ce14198f9e6d9f6098fc3d256b286b79cd66))
* **deps:** Bump go.opentelemetry.io/otel/sdk ([#37](https://github.com/inference-gateway/operator/issues/37)) ([c4706ea](https://github.com/inference-gateway/operator/commit/c4706ea69e2103b72f414ac22787e8f6a68c6758))
* **deps:** Bump the go_modules group across 1 directory with 3 updates ([#41](https://github.com/inference-gateway/operator/issues/41)) ([a92a4d7](https://github.com/inference-gateway/operator/commit/a92a4d7257f3cac535510395b9043d4aeaed1e11))
* **deps:** Bump to kubebuilder v4.13.1 dependency baseline ([#40](https://github.com/inference-gateway/operator/issues/40)) ([4ed5893](https://github.com/inference-gateway/operator/commit/4ed5893ddb810acb0120eb98182456b70336f0ba))

## [0.12.1](https://github.com/inference-gateway/operator/compare/v0.12.0...v0.12.1) (2025-08-01)

### ♻️ Improvements

* **api:** Rename A2A Custom Resource Definition to Agent ([#36](https://github.com/inference-gateway/operator/issues/36)) ([e68cadf](https://github.com/inference-gateway/operator/commit/e68cadfc33019d07fd32531f746931a48afba650))

### 🔧 Miscellaneous

* **issue-templates:** Add bug report, feature request, and refactor request templates ([dd77567](https://github.com/inference-gateway/operator/commit/dd77567b1aac9c737c5fbe01cbbd44fc580c9fb0))

## [0.12.0](https://github.com/inference-gateway/operator/compare/v0.11.1...v0.12.0) (2025-07-29)

### ✨ Features

* **gateway:** Add ServiceAccount for RBAC configuration to Gateway CRD ([#33](https://github.com/inference-gateway/operator/issues/33)) ([dda8cc6](https://github.com/inference-gateway/operator/commit/dda8cc65ccb2deff9b300c7e1e48430006c50004))

### ♻️ Improvements

* **a2a:** Remove A2A_SERVICE_DISCOVERY_ENDPOINTS environment variable ([#34](https://github.com/inference-gateway/operator/issues/34)) ([987171c](https://github.com/inference-gateway/operator/commit/987171c82c2383b4945ebd2ee2844c2bd8e1d995)), closes [#29](https://github.com/inference-gateway/operator/issues/29)
* **controller:** Rename ENABLE_AUTH environment variable to AUTH_ENABLE ([#30](https://github.com/inference-gateway/operator/issues/30)) ([86fe434](https://github.com/inference-gateway/operator/commit/86fe43417148859006bccd19b1590f249f2f4e15)), closes [#28](https://github.com/inference-gateway/operator/issues/28)
* **gateway:** Rename ENABLE_TELEMETRY to TELEMETRY_ENABLE ([#31](https://github.com/inference-gateway/operator/issues/31)) ([adbaefc](https://github.com/inference-gateway/operator/commit/adbaefce0fee88503b077f5c18b70a31046abcd5)), closes [#26](https://github.com/inference-gateway/operator/issues/26)

### 🔨 Miscellaneous

* **deps:** Bump the go_modules group across 1 directory with 2 updates ([#24](https://github.com/inference-gateway/operator/issues/24)) ([76d5a51](https://github.com/inference-gateway/operator/commit/76d5a51b6620f0d7d67f26ed051a232494b959bd))

## [0.11.1](https://github.com/inference-gateway/operator/compare/v0.11.0...v0.11.1) (2025-07-29)

### 🐛 Bug Fixes

* **a2a:** Rename A2A_SERVICE_DISCOVERY_ENABLED to A2A_SERVICE_DISCOVERY_ENABLE ([#27](https://github.com/inference-gateway/operator/issues/27)) ([78ed5c0](https://github.com/inference-gateway/operator/commit/78ed5c071de902b4e8f36d378c57a1f953aca4b9)), closes [#25](https://github.com/inference-gateway/operator/issues/25)

## [0.11.0](https://github.com/inference-gateway/operator/compare/v0.10.0...v0.11.0) (2025-07-28)

### ✨ Features

* **a2a:** Add automatic pod restart on configuration changes ([#20](https://github.com/inference-gateway/operator/issues/20)) ([307fee2](https://github.com/inference-gateway/operator/commit/307fee286f6d81b4e0de2f020e32386d50bd6584))

### ♻️ Improvements

* **a2a:** Simplify Service Discovery to use CRD-based approach ([#21](https://github.com/inference-gateway/operator/issues/21)) ([121e33b](https://github.com/inference-gateway/operator/commit/121e33bacdb08d1e0109ca77946902b201a4b17b)), closes [#19](https://github.com/inference-gateway/operator/issues/19)

### 👷 CI

* Consolidate linting and build processes into a single CI workflow ([#22](https://github.com/inference-gateway/operator/issues/22)) ([f4591e9](https://github.com/inference-gateway/operator/commit/f4591e94275ce37d63efcedfae0c0bd429bd78f8))

### 📚 Documentation

* **examples:** Add Google provider support ([#23](https://github.com/inference-gateway/operator/issues/23)) ([879e762](https://github.com/inference-gateway/operator/commit/879e762ad5477e5d159e5d0647f57f985fcfa720)), closes [#17](https://github.com/inference-gateway/operator/issues/17)

## [0.10.0](https://github.com/inference-gateway/operator/compare/v0.9.0...v0.10.0) (2025-07-27)

### ✨ Features

* **a2a:** Add service discovery configuration to Gateway CRD ([#16](https://github.com/inference-gateway/operator/issues/16)) ([e96edce](https://github.com/inference-gateway/operator/commit/e96edce476d6336d73c007ad814ac4435402fa41))

### 👷 CI

* Add Claude Code GitHub Workflow ([#15](https://github.com/inference-gateway/operator/issues/15)) ([cb6f20b](https://github.com/inference-gateway/operator/commit/cb6f20b7315513de2682d6cef82e32c28f75c2c3))

### 📚 Documentation

* Add CLAUDE.md for project guidance and development workflow ([f10a8f6](https://github.com/inference-gateway/operator/commit/f10a8f6177b8fc84c8d8d7053c9ec6c6982a5f5e))

### 🔧 Miscellaneous

* Add new line at the end of the file ([6fe02fa](https://github.com/inference-gateway/operator/commit/6fe02fa80c420bce17ea07c1cba39e2f56e6fd7d))
* Update custom instructions to include pre-commit hook installation ([e038f10](https://github.com/inference-gateway/operator/commit/e038f10b6d3ced3f7b6a8e00f7ebf0119faa6c8f))

## [0.9.0](https://github.com/inference-gateway/operator/compare/v0.8.0...v0.9.0) (2025-06-28)

### ✨ Features

* Implement MCP (Model Context Protocol) resource and controller with RBAC roles ([#12](https://github.com/inference-gateway/operator/issues/12)) ([ee8c869](https://github.com/inference-gateway/operator/commit/ee8c8690c7daf13663ff37f1e54c45b926838e01))

### 📚 Documentation

* **fix:** Correct emoji rendering in API Overview section of README ([0481b4f](https://github.com/inference-gateway/operator/commit/0481b4f104f52f8836f62827c80aef60461c31c0))

## [0.8.0](https://github.com/inference-gateway/operator/compare/v0.7.0...v0.8.0) (2025-06-27)

### ✨ Features

* Add A2AServer custom resource and controller ([#4](https://github.com/inference-gateway/operator/issues/4)) ([27d0161](https://github.com/inference-gateway/operator/commit/27d0161d8b8eb1ed0e13411463bc0f1f5d7b8b1b))

## [0.7.0](https://github.com/inference-gateway/operator/compare/v0.6.0...v0.7.0) (2025-06-26)

### ✨ Features

* Add URL field to GatewayStatus and update related configurations ([188e30a](https://github.com/inference-gateway/operator/commit/188e30a638a42cf4d5310cb1198db26a66ac6fd4))

### 🐛 Bug Fixes

* Simplify reconcileGatewayStatus and improve URL update logic ([4315965](https://github.com/inference-gateway/operator/commit/4315965df6319e8106a39ae67777878f6da0b505))

## [0.6.0](https://github.com/inference-gateway/operator/compare/v0.5.3...v0.6.0) (2025-06-25)

### ✨ Features

* Add 'enabled' field to ProviderSpec and update related configurations ([3cca5a1](https://github.com/inference-gateway/operator/commit/3cca5a152694cf9a463c8efb73ef1029c3223e25))

## [0.5.3](https://github.com/inference-gateway/operator/compare/v0.5.2...v0.5.3) (2025-06-25)

### ♻️ Improvements

* Improve the overall configurations experience of the Gateway ([#9](https://github.com/inference-gateway/operator/issues/9)) ([e06faf5](https://github.com/inference-gateway/operator/commit/e06faf5a5ae839fb4dfc803ae9d2b811271a60fa))

### 📚 Documentation

* **fix:** Update secret names and API URLs in gateway configuration files ([aa1b104](https://github.com/inference-gateway/operator/commit/aa1b104ea847d2b4e5ef486d0b5fe5a3040e3e5a))
* Update AI provider configuration to use environment variables from ConfigMap and Secret ([46162e7](https://github.com/inference-gateway/operator/commit/46162e7cc52f5d23435e053a6fbb4f3b90d540aa))

## [0.5.2](https://github.com/inference-gateway/operator/compare/v0.5.1...v0.5.2) (2025-06-23)

### 🐛 Bug Fixes

* Make deployment more configurable ([#8](https://github.com/inference-gateway/operator/issues/8)) ([f21d13d](https://github.com/inference-gateway/operator/commit/f21d13df8b93ed28fcd5e80503995f067250b661))

## [0.5.1](https://github.com/inference-gateway/operator/compare/v0.5.0...v0.5.1) (2025-06-23)

### ♻️ Improvements

* Remove redundant comment in e2e test for controller pod description ([d8c3a32](https://github.com/inference-gateway/operator/commit/d8c3a32d2b41b645002a9a045018ae933011c351))

### 🐛 Bug Fixes

* Correct symlink path for pre-commit hook activation ([84c19a2](https://github.com/inference-gateway/operator/commit/84c19a2d8443eebab12bb9a73e115b1cf0a13000))
* Make ssl configuration of nginx more explicit ([#5](https://github.com/inference-gateway/operator/issues/5)) ([8c9875c](https://github.com/inference-gateway/operator/commit/8c9875c47439ca1892d5b7ce932bb29534982020))
* Preserve existing annotations when updating deployment template ([#7](https://github.com/inference-gateway/operator/issues/7)) ([acfa571](https://github.com/inference-gateway/operator/commit/acfa57153b76342d55356d71067b795a1facdf55))

### 🔨 Miscellaneous

* Add .gitattributes to manage linguist settings for hooks and manifests ([87405d0](https://github.com/inference-gateway/operator/commit/87405d05c0d20b36c2140b4565d40bf55d9d7596))
* Add missing test task to pre-commit hook for improved code quality ([656ca7a](https://github.com/inference-gateway/operator/commit/656ca7a66356c05e59abd57bbd970943a5fe4e13))
* Add operator-sdk installation and update zsh autocompletions ([7e8a19e](https://github.com/inference-gateway/operator/commit/7e8a19e6c852688f49223b55e7e7eb2eca71d9b0))
* Add pre-commit hook and update Taskfile for activation/deactivation ([7a18069](https://github.com/inference-gateway/operator/commit/7a18069ada2d8b4af01c8aaad878797d9568bfd7))

## [0.5.0](https://github.com/inference-gateway/operator/compare/v0.4.0...v0.5.0) (2025-06-23)

### ✨ Features

* Enhance Ingress configuration with host and TLS options ([#3](https://github.com/inference-gateway/operator/issues/3)) ([83fb37c](https://github.com/inference-gateway/operator/commit/83fb37c30cec55e8c404233ff8b693588ef2f3ff))

### ♻️ Improvements

* Improve logging verbosity and streamline HPA reconciliation logic ([3e48073](https://github.com/inference-gateway/operator/commit/3e48073643fdde4b7a7f15cfe4638299a4e10d92))

## [0.4.0](https://github.com/inference-gateway/operator/compare/v0.3.5...v0.4.0) (2025-06-22)

### ✨ Features

* Add Horizontal Pod Auto Scaling (HPA) to Gateway ([#2](https://github.com/inference-gateway/operator/issues/2)) ([6d766e9](https://github.com/inference-gateway/operator/commit/6d766e943d10f8d20822aa0ce22cfe7751c62007))

## [0.3.5](https://github.com/inference-gateway/operator/compare/v0.3.4...v0.3.5) (2025-06-21)

### 🐛 Bug Fixes

* **examples:** Add Namespace definition to gateway-complete and gateway-minimal examples ([344840c](https://github.com/inference-gateway/operator/commit/344840c41d451dbdba3b579f53ec8725e3b74e8e))
* **tests:** Ensure test namespace is labeled and cleaned up properly ([acaba15](https://github.com/inference-gateway/operator/commit/acaba156f2f0f24fb600ec948471c350a8a2eb6d))

## [0.3.4](https://github.com/inference-gateway/operator/compare/v0.3.3...v0.3.4) (2025-06-21)

### 🐛 Bug Fixes

* **rbac:** Add permissions for namespaces to ClusterRole and Role ([bf6feff](https://github.com/inference-gateway/operator/commit/bf6feffb7cda38be001b4cdbd71c11d11e0dd56f))

## [0.3.3](https://github.com/inference-gateway/operator/compare/v0.3.2...v0.3.3) (2025-06-21)

### ♻️ Improvements

* Enhance namespace watching and metrics configuration in operator ([10b5f30](https://github.com/inference-gateway/operator/commit/10b5f3004014fcb4a34d225aef76bbb6fbca1ad1))
* **examples:** Remove operator related configurations from the examples, WATCH_NAMESPACE_SELECTOR is configured on the operator not on the consumer / user Gateway crd. ([fd139dd](https://github.com/inference-gateway/operator/commit/fd139dd7cb5a74e09dc00ad701743137cb2f98e5))

### 🐛 Bug Fixes

* Refactor operator references and update service account names in manifests ([7d33e62](https://github.com/inference-gateway/operator/commit/7d33e626103368626695f5d7c12c17d32411971c))
* Update deployment path from 'manager' to 'operator' in Taskfile ([e268fc9](https://github.com/inference-gateway/operator/commit/e268fc95e3db3254f1fa76f62586b44e9179cc40))

### ✅ Miscellaneous

* **fix:** Rename context from 'Manager' to 'Operator' in e2e tests ([823050a](https://github.com/inference-gateway/operator/commit/823050aa949e9633fbce1e8943ade0e15f41f88c))

## [0.3.2](https://github.com/inference-gateway/operator/compare/v0.3.1...v0.3.2) (2025-06-21)

### 🐛 Bug Fixes

* Rename 'manager' to 'operator' in Dockerfiles and Kubernetes manifests ([76f1309](https://github.com/inference-gateway/operator/commit/76f130936f736331cc706e9e3b33d77f7d51772b))

## [0.3.1](https://github.com/inference-gateway/operator/compare/v0.3.0...v0.3.1) (2025-06-21)

### 🐛 Bug Fixes

* Keep it simple - refactor artifact uploads and add CRD manifest ([15352ef](https://github.com/inference-gateway/operator/commit/15352ef4d22524d4fa970f45dca94c3f36cf0332))
* Update namespace references from 'operator-system' to 'inference-gateway-system' ([627dfe7](https://github.com/inference-gateway/operator/commit/627dfe73e184852e554efb1d7c9511731bbdb755))

## [0.3.0](https://github.com/inference-gateway/operator/compare/v0.2.1...v0.3.0) (2025-06-21)

### ✨ Features

* Add CRD and installation manifests for Inference Gateway ([997ca32](https://github.com/inference-gateway/operator/commit/997ca32af714464fd687651f29bab06571c462a9))

### 🐛 Bug Fixes

* Correct emoji in the Table of Contents for Installation section ([5713913](https://github.com/inference-gateway/operator/commit/5713913464802b37da8a5bd8be347405fc38a97d))

## [0.2.1](https://github.com/inference-gateway/operator/compare/v0.2.0...v0.2.1) (2025-06-21)

### 🐛 Bug Fixes

* Remove darwin and arm support from builds in goreleaser configuration ([c914265](https://github.com/inference-gateway/operator/commit/c91426521959850320615f58a1cf545387ade584))
* Remove standalone binaries artifact upload step from GitHub Actions workflow, keep only the container push ([dd5c03e](https://github.com/inference-gateway/operator/commit/dd5c03ebffc4f2d4540fc39d99b8cbbc7310343c))

## [0.2.0](https://github.com/inference-gateway/operator/compare/v0.1.1...v0.2.0) (2025-06-21)

### ✨ Features

* Add GitHub Actions workflow for artifact management and container signing ([c8a228d](https://github.com/inference-gateway/operator/commit/c8a228dc2a558bf9d1bba876ad473a0c5dac008a))

### 👷 CI

* Update Go setup and linter versions in lint.yml ([6e0033f](https://github.com/inference-gateway/operator/commit/6e0033feba073a25ed3357532b0ec8c713abe103))

### 🔧 Miscellaneous

* Add .editorconfig for consistent code formatting ([f3f7292](https://github.com/inference-gateway/operator/commit/f3f7292e8150fe293d2c32eccc50902254e455a0))

## [0.1.1](https://github.com/inference-gateway/operator/compare/v0.1.0...v0.1.1) (2025-06-21)

### ♻️ Improvements

* Rename task commands for cluster management in Taskfile and update E2E test script ([1631bd4](https://github.com/inference-gateway/operator/commit/1631bd42b77cc4d798e7925b8ade2d10b06ee7c6))

### 🔧 Miscellaneous

* Update Go version to 1.24 in CONTRIBUTING.md and README.md ([4e42997](https://github.com/inference-gateway/operator/commit/4e42997f1230ad573bba8387f6772f80b58ddf1a))
* Update Go version to 1.24 in Dockerfile and go.mod ([f603e65](https://github.com/inference-gateway/operator/commit/f603e65ebf86364dfe4d66b88ee4730ad142a695))
