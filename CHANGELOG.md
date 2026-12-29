# Changelog

## [0.36.0](https://github.com/terrakube-io/terraform-provider-terrakube/compare/v0.35.1...v0.36.0) (2026-12-29)


### Features

* **provider:** authentication with identity token from a named env var ([#338](https://github.com/terrakube-io/terraform-provider-terrakube/issues/338)) ([ce19ac1](https://github.com/terrakube-io/terraform-provider-terrakube/commit/ce19ac119fed7b153aea08cc92d042db870beccd))
* **workspace_cli:** add folder attribute ([#336](https://github.com/terrakube-io/terraform-provider-terrakube/issues/336)) ([935adf2](https://github.com/terrakube-io/terraform-provider-terrakube/commit/935adf2b097c7f9ec74450f1321081ade4450d76))


### Bug Fixes

* **deps:** bump golang.org/x/net and Go to fix govulncheck findings ([#340](https://github.com/terrakube-io/terraform-provider-terrakube/issues/340)) ([f0a9684](https://github.com/terrakube-io/terraform-provider-terrakube/commit/f0a9684884b3f5889bf56713b142012b71b3bfad))
* **webhook_v2:** set remote_hook_id on create, and add acceptance tests for webhooks ([#326](https://github.com/terrakube-io/terraform-provider-terrakube/issues/326)) ([3a2787d](https://github.com/terrakube-io/terraform-provider-terrakube/commit/3a2787d031f501f4522e1909a589e6b04e2033c5))

## [0.35.1](https://github.com/terrakube-io/terraform-provider-terrakube/compare/v0.35.0...v0.35.1) (2026-12-05)


### Bug Fixes

* **vcs:** set connect_url on read, and add acceptance tests for VCS, SSH and agents ([#319](https://github.com/terrakube-io/terraform-provider-terrakube/issues/319)) ([5769072](https://github.com/terrakube-io/terraform-provider-terrakube/commit/5769072803dcd074212ced5064012b2820a14af8)), closes [#214](https://github.com/terrakube-io/terraform-provider-terrakube/issues/214)

## [0.35.0](https://github.com/terrakube-io/terraform-provider-terrakube/compare/v0.34.0...v0.35.0) (2026-12-04)


### ⚠ BREAKING CHANGES

* **provider:** a plan that changes one of these attributes now destroys the object and creates it under the new parent, instead of an update that left the object under its old parent. To keep the existing object, set the attribute back to its current value.

### Features

* **module:** expose registry_path and latest_version ([#301](https://github.com/terrakube-io/terraform-provider-terrakube/issues/301)) ([3d93763](https://github.com/terrakube-io/terraform-provider-terrakube/commit/3d937637524e52fedc6ac5ded5172b187f1a68b6))
* **output:** add the terrakube_output ephemeral resource ([#302](https://github.com/terrakube-io/terraform-provider-terrakube/issues/302)) ([53ce0cf](https://github.com/terrakube-io/terraform-provider-terrakube/commit/53ce0cfac21e0cf6ecdf766519382b1710ac456f))
* **provider:** add resource identity to every importable resource ([#305](https://github.com/terrakube-io/terraform-provider-terrakube/issues/305)) ([a3df057](https://github.com/terrakube-io/terraform-provider-terrakube/commit/a3df05736047f4782e9987c88fa830cde6ecec0d))
* **registry:** add provider version and implementation resources ([#259](https://github.com/terrakube-io/terraform-provider-terrakube/issues/259)) ([64eaa90](https://github.com/terrakube-io/terraform-provider-terrakube/commit/64eaa901f84a60586b07afad04432174026fd89e))
* **registry:** add terrakube_registry_provider resource and data source ([#258](https://github.com/terrakube-io/terraform-provider-terrakube/issues/258)) ([b32aeb5](https://github.com/terrakube-io/terraform-provider-terrakube/commit/b32aeb5b4367024d905fb59a34002288d2724386))
* **workspace:** manage remote state sharing ([#300](https://github.com/terrakube-io/terraform-provider-terrakube/issues/300)) ([afc0b9d](https://github.com/terrakube-io/terraform-provider-terrakube/commit/afc0b9d01338418076215d5fa397c4f0bd13939d))


### Bug Fixes

* **collection_reference:** accept the documented four-part import ID ([#303](https://github.com/terrakube-io/terraform-provider-terrakube/issues/303)) ([c847a2f](https://github.com/terrakube-io/terraform-provider-terrakube/commit/c847a2f946da2776e42f6cf3fcb7cded2567cbe9))
* **provider:** mark the token attribute as sensitive ([#260](https://github.com/terrakube-io/terraform-provider-terrakube/issues/260)) ([d4f9882](https://github.com/terrakube-io/terraform-provider-terrakube/commit/d4f9882e382d2f461f60d0c20640d915a95bb346))
* **provider:** replace a resource when its parent ID changes ([#304](https://github.com/terrakube-io/terraform-provider-terrakube/issues/304)) ([b1da501](https://github.com/terrakube-io/terraform-provider-terrakube/commit/b1da50145efda1d052c255da522a7fd712d65a24))
* quote names and require one exact match in three more data sources ([#277](https://github.com/terrakube-io/terraform-provider-terrakube/issues/277)) ([e050e35](https://github.com/terrakube-io/terraform-provider-terrakube/commit/e050e351c7fb81f96a93d973267b33a33f14afb4))
* **workspace:** clear a deleted workspace's links ([#313](https://github.com/terrakube-io/terraform-provider-terrakube/issues/313)) ([650a127](https://github.com/terrakube-io/terraform-provider-terrakube/commit/650a1270f1744a24e78f0b9c733bd51eb3cdfabf)), closes [#312](https://github.com/terrakube-io/terraform-provider-terrakube/issues/312)


### Code Refactoring

* **provider:** move access, notification and workspace data sources to terrakube-go ([#293](https://github.com/terrakube-io/terraform-provider-terrakube/issues/293)) ([b0a527f](https://github.com/terrakube-io/terraform-provider-terrakube/commit/b0a527ff53be5afcefc964454621d092775f89ea))
* **provider:** move collection, collection_item and collection_reference to terrakube-go ([#281](https://github.com/terrakube-io/terraform-provider-terrakube/issues/281)) ([2f2f522](https://github.com/terrakube-io/terraform-provider-terrakube/commit/2f2f52231fd5e43e949bfebdef7bedb054ffaa21))
* **provider:** move module, collection, variable and registry provider data sources to terrakube-go ([#292](https://github.com/terrakube-io/terraform-provider-terrakube/issues/292)) ([30af961](https://github.com/terrakube-io/terraform-provider-terrakube/commit/30af961a482cccc002b8cfea54ddc3102e9f27ce))
* **provider:** move nine data sources to terrakube-go ([#291](https://github.com/terrakube-io/terraform-provider-terrakube/issues/291)) ([6399d3c](https://github.com/terrakube-io/terraform-provider-terrakube/commit/6399d3cef5ea2ac270a12637e311608e08018a73))
* **provider:** move organization and workspace notification configurations to terrakube-go ([#287](https://github.com/terrakube-io/terraform-provider-terrakube/issues/287)) ([3963f63](https://github.com/terrakube-io/terraform-provider-terrakube/commit/3963f634c4c108ec20e75e7d2f93bf1e7f5d67c3))
* **provider:** move organization_variable and workspace_variable to terrakube-go ([#283](https://github.com/terrakube-io/terraform-provider-terrakube/issues/283)) ([9bb48b1](https://github.com/terrakube-io/terraform-provider-terrakube/commit/9bb48b1cf6e665627246961660aba2c9e82ee7a0))
* **provider:** move organization, tag, template and project to terrakube-go ([#280](https://github.com/terrakube-io/terraform-provider-terrakube/issues/280)) ([6e97a2d](https://github.com/terrakube-io/terraform-provider-terrakube/commit/6e97a2dc28f168763ba871596f061443ced0b588))
* **provider:** move output and policy data sources to terrakube-go ([#294](https://github.com/terrakube-io/terraform-provider-terrakube/issues/294)) ([2179a79](https://github.com/terrakube-io/terraform-provider-terrakube/commit/2179a794e4a6fa19f17b4267a17468510f86a3b2))
* **provider:** move policy_set, policy_set_parameter, policy_attachment and policy_exemption to terrakube-go ([#288](https://github.com/terrakube-io/terraform-provider-terrakube/issues/288)) ([ae51b36](https://github.com/terrakube-io/terraform-provider-terrakube/commit/ae51b369639a2b57480a73858c080614fd423ce0))
* **provider:** move registry provider, version and implementation to terrakube-go ([#290](https://github.com/terrakube-io/terraform-provider-terrakube/issues/290)) ([eb687e1](https://github.com/terrakube-io/terraform-provider-terrakube/commit/eb687e14a675aa9ade1e8b0657b66f3006d44f48))
* **provider:** move ssh, vcs, self_hosted_agent, module and federated credentials to terrakube-go ([#284](https://github.com/terrakube-io/terraform-provider-terrakube/issues/284)) ([bd63e7b](https://github.com/terrakube-io/terraform-provider-terrakube/commit/bd63e7b047d5d3cbc8b5c6611658b258352c773d))
* **provider:** move team, team_token, project_access and workspace_access to terrakube-go ([#285](https://github.com/terrakube-io/terraform-provider-terrakube/issues/285)) ([c4b2004](https://github.com/terrakube-io/terraform-provider-terrakube/commit/c4b2004a78f3d7b98ceaa154ecdf3c2e623d1690))
* **provider:** move workspace_cli, workspace_vcs, workspace_tag, workspace_schedule and workspace_run_trigger to terrakube-go ([#286](https://github.com/terrakube-io/terraform-provider-terrakube/issues/286)) ([f388966](https://github.com/terrakube-io/terraform-provider-terrakube/commit/f3889666dc558eae68fa1adb876bf5fc3a22eeae))
* **provider:** move workspace_webhook v2 and workspace_webhook_event to terrakube-go ([#289](https://github.com/terrakube-io/terraform-provider-terrakube/issues/289)) ([5d02901](https://github.com/terrakube-io/terraform-provider-terrakube/commit/5d029014e28893a7c21b67db0793bf5236036b91))
* **provider:** remove the hand-written HTTP client ([#295](https://github.com/terrakube-io/terraform-provider-terrakube/issues/295)) ([d7124e1](https://github.com/terrakube-io/terraform-provider-terrakube/commit/d7124e1498cccf6c50855fd4f17091b9d805904b))

## [0.34.0](https://github.com/terrakube-io/terraform-provider-terrakube/compare/v0.33.1...v0.34.0) (2026-11-18)


### Features

* **workspace_run_trigger:** add terrakube_workspace_run_trigger data source ([#263](https://github.com/terrakube-io/terraform-provider-terrakube/issues/263)) ([1623f33](https://github.com/terrakube-io/terraform-provider-terrakube/commit/1623f33a4265139010c011a89cb9d8c137da4462))
* **workspace_schedule:** add terrakube_workspace_schedule data source ([#264](https://github.com/terrakube-io/terraform-provider-terrakube/issues/264)) ([492b997](https://github.com/terrakube-io/terraform-provider-terrakube/commit/492b99727ffa8cf2a3662c366e82414b0adf17b0))
* **workspace_schedule:** validate the cron expression at plan time ([#253](https://github.com/terrakube-io/terraform-provider-terrakube/issues/253)) ([225fb69](https://github.com/terrakube-io/terraform-provider-terrakube/commit/225fb69bffbe5c38b5b0a9c093b130fd41e352cf))


### Bug Fixes

* report failed deletes in every resource, and finish the resource tests ([#257](https://github.com/terrakube-io/terraform-provider-terrakube/issues/257)) ([b038b70](https://github.com/terrakube-io/terraform-provider-terrakube/commit/b038b70398bc7faa8c604e058af7b36a0d770f2b))
* report failed deletes, and test six more resources ([#255](https://github.com/terrakube-io/terraform-provider-terrakube/issues/255)) ([9ae7f12](https://github.com/terrakube-io/terraform-provider-terrakube/commit/9ae7f1296e101cff297666a7bbcd0b37a408997f))


### Code Refactoring

* **provider:** add a shared terrakube-go client ([#269](https://github.com/terrakube-io/terraform-provider-terrakube/issues/269)) ([2969aa9](https://github.com/terrakube-io/terraform-provider-terrakube/commit/2969aa9d5864865207a606cd99c6302a0cb21cd4))

## [0.33.1](https://github.com/terrakube-io/terraform-provider-terrakube/compare/v0.33.0...v0.33.1) (2026-11-14)


### Bug Fixes

* **notification:** clear the signing secret when it is removed ([#241](https://github.com/terrakube-io/terraform-provider-terrakube/issues/241)) ([6352a07](https://github.com/terrakube-io/terraform-provider-terrakube/commit/6352a0756460e9373889ae11da73acdecaf02d37))

## [0.33.0](https://github.com/terrakube-io/terraform-provider-terrakube/compare/v0.32.1...v0.33.0) (2026-11-14)


### Features

* **access:** add project_access and workspace_access data sources ([#237](https://github.com/terrakube-io/terraform-provider-terrakube/issues/237)) ([510716c](https://github.com/terrakube-io/terraform-provider-terrakube/commit/510716cf22d946395bae82ad72d9e08ee2794bca))
* **collection:** add collection and collection_item data sources ([#235](https://github.com/terrakube-io/terraform-provider-terrakube/issues/235)) ([7fe28e7](https://github.com/terrakube-io/terraform-provider-terrakube/commit/7fe28e717a4f65413912a9bf880fc6ad0e1c052a))
* **module:** add terrakube_module data source ([#231](https://github.com/terrakube-io/terraform-provider-terrakube/issues/231)) ([2bdc785](https://github.com/terrakube-io/terraform-provider-terrakube/commit/2bdc785b017580c79315208395adf699b7c082e4))
* **variable:** add organization_variable and workspace_variable data sources ([#232](https://github.com/terrakube-io/terraform-provider-terrakube/issues/232)) ([e30b5dc](https://github.com/terrakube-io/terraform-provider-terrakube/commit/e30b5dcd5a06922daf09cc836b93114bc99ca93c))


### Bug Fixes

* **data-source:** require exactly one match in project, team and federated_credential ([#239](https://github.com/terrakube-io/terraform-provider-terrakube/issues/239)) ([4dd54f3](https://github.com/terrakube-io/terraform-provider-terrakube/commit/4dd54f3318dadae2f68248f0925b1fc23651c95e))
* **data-source:** return an error when a lookup finds nothing ([#238](https://github.com/terrakube-io/terraform-provider-terrakube/issues/238)) ([5de3700](https://github.com/terrakube-io/terraform-provider-terrakube/commit/5de37008eeb10de2161e4b6bfba1a79e1dd4c8c0))
* **workspace_schedule:** make import work with workspace_id,id ([#230](https://github.com/terrakube-io/terraform-provider-terrakube/issues/230)) ([ab3292b](https://github.com/terrakube-io/terraform-provider-terrakube/commit/ab3292bea8533cc14fda68a7e3200ac461dfe0d9))
* **workspace-tag:** escape backslashes in rsqlQuote ([#236](https://github.com/terrakube-io/terraform-provider-terrakube/issues/236)) ([7398c94](https://github.com/terrakube-io/terraform-provider-terrakube/commit/7398c9475b6fff7822c5c523b7d8f466cd169ee5))

## [0.32.1](https://github.com/terrakube-io/terraform-provider-terrakube/compare/v0.32.0...v0.32.1) (2026-11-14)


### Bug Fixes

* **ci:** quote label colors so label-sync reads them as strings ([#219](https://github.com/terrakube-io/terraform-provider-terrakube/issues/219)) ([03cb796](https://github.com/terrakube-io/terraform-provider-terrakube/commit/03cb796bb333e331e284fd942282e278afe8226e))
* **ci:** quote label descriptions that contain commas ([#225](https://github.com/terrakube-io/terraform-provider-terrakube/issues/225)) ([2502f0a](https://github.com/terrakube-io/terraform-provider-terrakube/commit/2502f0a0cd178cc8312db64cfa0ac5ee1954d488))
* **deps:** update Go and modules to clear govulncheck findings ([#215](https://github.com/terrakube-io/terraform-provider-terrakube/issues/215)) ([ee6ea7e](https://github.com/terrakube-io/terraform-provider-terrakube/commit/ee6ea7e59060fa25288b290380324c31e5e5adae))

## [0.32.0](https://github.com/terrakube-io/terraform-provider-terrakube/compare/v0.31.0...v0.32.0) (2026-11-13)


### ⚠ BREAKING CHANGES

* **variable:** mark value as sensitive on workspace and organization variables ([#192](https://github.com/terrakube-io/terraform-provider-terrakube/issues/192))

### Features

* **notification:** add write-only signing_secret_wo ([#199](https://github.com/terrakube-io/terraform-provider-terrakube/issues/199)) ([f2b2e74](https://github.com/terrakube-io/terraform-provider-terrakube/commit/f2b2e74b16e3a7084e8963511718d0a41491381f))
* **ssh:** add write-only private_key_wo ([#198](https://github.com/terrakube-io/terraform-provider-terrakube/issues/198)) ([11f9bec](https://github.com/terrakube-io/terraform-provider-terrakube/commit/11f9beca78ba1bc5977e2a441c578812e0334025))
* **variable:** add write-only value_wo to workspace and organization variables ([#183](https://github.com/terrakube-io/terraform-provider-terrakube/issues/183)) ([30e302d](https://github.com/terrakube-io/terraform-provider-terrakube/commit/30e302da1370ae2b24b23d552cb0056b03073c24))
* **vcs:** add write-only client_secret_wo and private_key_wo ([#193](https://github.com/terrakube-io/terraform-provider-terrakube/issues/193)) ([be50c8e](https://github.com/terrakube-io/terraform-provider-terrakube/commit/be50c8e23fbab206962bf0bdaab6a983903a3c9c))


### Bug Fixes

* **notification:** keep signing_secret, which Terrakube never returns ([#197](https://github.com/terrakube-io/terraform-provider-terrakube/issues/197)) ([77e85dd](https://github.com/terrakube-io/terraform-provider-terrakube/commit/77e85ddd85c2b98f76a527aee49b082394f71f39)), closes [#196](https://github.com/terrakube-io/terraform-provider-terrakube/issues/196)
* **variable:** mark value as sensitive on workspace and organization variables ([#192](https://github.com/terrakube-io/terraform-provider-terrakube/issues/192)) ([cc03f60](https://github.com/terrakube-io/terraform-provider-terrakube/commit/cc03f600c478e06b10bc1b2601c129f89bbc3e2b)), closes [#189](https://github.com/terrakube-io/terraform-provider-terrakube/issues/189)

## Changelog

Generated by [release-please](https://github.com/googleapis/release-please). See
[RELEASING.md](RELEASING.md).

Releases up to 0.31.0 are on the
[GitHub releases page](https://github.com/terrakube-io/terraform-provider-terrakube/releases).
