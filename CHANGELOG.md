# Changelog

## [0.4.3](https://github.com/zkrebbekx/go-mermaid/compare/v0.4.2...v0.4.3) (2026-12-23)


### Bug Fixes

* **flowchart:** keep delimiters inside a quoted shape label as text ([#99](https://github.com/zkrebbekx/go-mermaid/issues/99)) ([5c68efc](https://github.com/zkrebbekx/go-mermaid/commit/5c68efc1ed931d6a46ed38571fc25f002fd125fd))

## [0.4.2](https://github.com/zkrebbekx/go-mermaid/compare/v0.4.1...v0.4.2) (2026-12-23)


### Features

* add the architecture diagram type ([#96](https://github.com/zkrebbekx/go-mermaid/issues/96)) ([05095ed](https://github.com/zkrebbekx/go-mermaid/commit/05095ed2686272d58b91f26546c5e8601dc77192))
* add the treemap diagram type ([#95](https://github.com/zkrebbekx/go-mermaid/issues/95)) ([59858ca](https://github.com/zkrebbekx/go-mermaid/commit/59858ca8368ad9d4b1ea1b62c93c5cb72bf8e4a9))
* add the ZenUML diagram type ([#97](https://github.com/zkrebbekx/go-mermaid/issues/97)) ([3789cf4](https://github.com/zkrebbekx/go-mermaid/commit/3789cf4545f82bdf4fa4f168135e3f2a84d5fcd0))


### Bug Fixes

* keep SVG well-formed for invalid UTF-8 and control characters ([#94](https://github.com/zkrebbekx/go-mermaid/issues/94)) ([c274220](https://github.com/zkrebbekx/go-mermaid/commit/c27422090cb289227597e8e3bcad1452478509ba))

## [0.4.1](https://github.com/zkrebbekx/go-mermaid/compare/v0.4.0...v0.4.1) (2026-12-23)


### Features

* **sequence:** draw sequence diagrams the way mermaid.js does ([#91](https://github.com/zkrebbekx/go-mermaid/issues/91)) ([d5d1845](https://github.com/zkrebbekx/go-mermaid/commit/d5d1845c4a08c20fae7cef741c7abd23a979e99b))


### Performance Improvements

* find SVG ids without a regular expression ([#92](https://github.com/zkrebbekx/go-mermaid/issues/92)) ([78efaa9](https://github.com/zkrebbekx/go-mermaid/commit/78efaa9b9ec51ec92b7a7e6be196f80d0b884d78))

## [0.4.0](https://github.com/zkrebbekx/go-mermaid/compare/v0.3.0...v0.4.0) (2026-12-23)


### ⚠ BREAKING CHANGES

* marker ids in the SVG change from arrow to m<hash>-arrow. CSS or scripts that select a marker by its id must use WithIDPrefix and select <prefix>-arrow.

### Features

* **class:** draw class diagrams the way mermaid.js does ([#89](https://github.com/zkrebbekx/go-mermaid/issues/89)) ([f0e4afd](https://github.com/zkrebbekx/go-mermaid/commit/f0e4afddd98e0dddd463f883186cca1c31ba7138))
* **er:** draw ER diagrams the way mermaid.js does ([#88](https://github.com/zkrebbekx/go-mermaid/issues/88)) ([9c7005b](https://github.com/zkrebbekx/go-mermaid/commit/9c7005bf616b0b755a54cf1f2a04d96a0f521d7e))
* give every SVG id a prefix, and add WithIDPrefix ([#87](https://github.com/zkrebbekx/go-mermaid/issues/87)) ([5b249be](https://github.com/zkrebbekx/go-mermaid/commit/5b249bee26975c305f7e9d2697a57db7eac5819b))

## [0.3.0](https://github.com/zkrebbekx/go-mermaid/compare/v0.2.2...v0.3.0) (2026-12-21)


### ⚠ BREAKING CHANGES

* **theme:** WithTheme(name) no longer finds a palette that an earlier render registered with WithCustomTheme(name, p). Pass WithCustomTheme to each render that uses the palette.

### Bug Fixes

* **theme:** scope WithCustomTheme palettes to one render ([#84](https://github.com/zkrebbekx/go-mermaid/issues/84)) ([8576e5c](https://github.com/zkrebbekx/go-mermaid/commit/8576e5cbe7725b432bb8ff4853cfed3d68e8dade))

## [0.2.2](https://github.com/zkrebbekx/go-mermaid/compare/v0.2.1...v0.2.2) (2026-12-21)


### Bug Fixes

* **flowchart:** decode entity codes in subgraph titles ([#82](https://github.com/zkrebbekx/go-mermaid/issues/82)) ([d2169e6](https://github.com/zkrebbekx/go-mermaid/commit/d2169e6c6104f997c8fa2ff43b7121fa7402bc95)), refs [#57](https://github.com/zkrebbekx/go-mermaid/issues/57)

## [0.2.1](https://github.com/zkrebbekx/go-mermaid/compare/v0.2.0...v0.2.1) (2026-12-21)


### Bug Fixes

* **deps:** update oksvg to v0.1.0 and x/image to v0.49.0 ([#80](https://github.com/zkrebbekx/go-mermaid/issues/80)) ([7657250](https://github.com/zkrebbekx/go-mermaid/commit/765725030dab43251bee9dc48745681e3629a446))

## [0.2.0](https://github.com/zkrebbekx/go-mermaid/compare/v0.1.7...v0.2.0) (2026-12-21)


### Bug Fixes

* **flowchart:** colour arrowheads like their line and keep one size ([#75](https://github.com/zkrebbekx/go-mermaid/issues/75)) ([061da2d](https://github.com/zkrebbekx/go-mermaid/commit/061da2d4746933f77f5285bc6de6c9a995bc0b48)), refs [#60](https://github.com/zkrebbekx/go-mermaid/issues/60)
* **flowchart:** decode entity codes such as #quot; in labels ([#73](https://github.com/zkrebbekx/go-mermaid/issues/73)) ([9c957e3](https://github.com/zkrebbekx/go-mermaid/commit/9c957e3ad7c0b6196b75c2139d6f5efb78f216a6)), refs [#57](https://github.com/zkrebbekx/go-mermaid/issues/57)
* **flowchart:** do not draw invisible ~~~ links ([#71](https://github.com/zkrebbekx/go-mermaid/issues/71)) ([e69a51c](https://github.com/zkrebbekx/go-mermaid/commit/e69a51c6370fd378bdd7023a241296a17a2931cf)), refs [#61](https://github.com/zkrebbekx/go-mermaid/issues/61)
* **flowchart:** size subgraph boxes to hold member edge labels ([#74](https://github.com/zkrebbekx/go-mermaid/issues/74)) ([f75d706](https://github.com/zkrebbekx/go-mermaid/commit/f75d70679f5b39008a77ee6e2e12b45eef71d34a)), refs [#56](https://github.com/zkrebbekx/go-mermaid/issues/56)
* **gallery:** detect stale PNGs after raster-only changes ([#76](https://github.com/zkrebbekx/go-mermaid/issues/76)) ([2760be4](https://github.com/zkrebbekx/go-mermaid/commit/2760be442387b25eb636b1f6427c4fecb4abf4f4)), refs [#62](https://github.com/zkrebbekx/go-mermaid/issues/62)
* **raster:** draw PNG text in a font with the widths layout measures ([#78](https://github.com/zkrebbekx/go-mermaid/issues/78)) ([526e4d0](https://github.com/zkrebbekx/go-mermaid/commit/526e4d0ab12bc40d18c7fb7424bd89b1ba5e1b1b)), refs [#55](https://github.com/zkrebbekx/go-mermaid/issues/55)
* **raster:** paint the theme page colour into PNGs ([#77](https://github.com/zkrebbekx/go-mermaid/issues/77)) ([ee33f5c](https://github.com/zkrebbekx/go-mermaid/commit/ee33f5c322010a21d57f2050eeecc695dbfa5aad)), refs [#58](https://github.com/zkrebbekx/go-mermaid/issues/58)


### Documentation

* describe the PNG page colour and font ([#79](https://github.com/zkrebbekx/go-mermaid/issues/79)) ([d7cf3b6](https://github.com/zkrebbekx/go-mermaid/commit/d7cf3b6d6ae0257238fd5af53238dc08f504a741))

## [0.1.7](https://github.com/zkrebbekx/go-mermaid/compare/v0.1.6...v0.1.7) (2026-12-21)


### Bug Fixes

* **cli:** list every supported diagram type in help ([#52](https://github.com/zkrebbekx/go-mermaid/issues/52)) ([631c7f3](https://github.com/zkrebbekx/go-mermaid/commit/631c7f3d80917b9e0607be9b30a5fa300dc88f1c)), refs [#51](https://github.com/zkrebbekx/go-mermaid/issues/51)
* **flowchart:** draw cross, circle and two-ended link heads ([#54](https://github.com/zkrebbekx/go-mermaid/issues/54)) ([7bf8afa](https://github.com/zkrebbekx/go-mermaid/commit/7bf8afa6205d511037b115da7b7dca6b3e496e57)), refs [#53](https://github.com/zkrebbekx/go-mermaid/issues/53)
* **layout:** reserve room for edge labels with label dummies ([#45](https://github.com/zkrebbekx/go-mermaid/issues/45)) ([c69543f](https://github.com/zkrebbekx/go-mermaid/commit/c69543f0533f0046db1973662b87bbf6f6cda150))
* **lexer:** accept quoted middle-form edge labels ([#48](https://github.com/zkrebbekx/go-mermaid/issues/48)) ([c5e37c0](https://github.com/zkrebbekx/go-mermaid/commit/c5e37c0a060e95cbfdb88e07fef8ce2f5916471e)), refs [#47](https://github.com/zkrebbekx/go-mermaid/issues/47)
* **raster:** round rects that set only rx or ry ([#50](https://github.com/zkrebbekx/go-mermaid/issues/50)) ([2dad047](https://github.com/zkrebbekx/go-mermaid/commit/2dad047cf2d34c6b51baf5da371d17fb7587a78f)), refs [#49](https://github.com/zkrebbekx/go-mermaid/issues/49)
* **raster:** scale stroke widths and dashes with the image ([#63](https://github.com/zkrebbekx/go-mermaid/issues/63)) ([25449aa](https://github.com/zkrebbekx/go-mermaid/commit/25449aa496e372a183dce8c4fc12123d2eb95f2f)), refs [#59](https://github.com/zkrebbekx/go-mermaid/issues/59)
* **sequence:** stop frame labels overlapping the first message ([#67](https://github.com/zkrebbekx/go-mermaid/issues/67)) ([734be22](https://github.com/zkrebbekx/go-mermaid/commit/734be225a36be2b4ce6fc3ea91b0f8bda16c8005))

## [0.1.6](https://github.com/zkrebbekx/go-mermaid/compare/v0.1.5...v0.1.6) (2026-09-10)


### Bug Fixes

* **deps:** patch golang.org/x/image and golang.org/x/net advisories ([#40](https://github.com/zkrebbekx/go-mermaid/issues/40)) ([2a04b3d](https://github.com/zkrebbekx/go-mermaid/commit/2a04b3d7f47d627051c40c921c153f1dc73100df))

## [0.1.5](https://github.com/zkrebbekx/go-mermaid/compare/v0.1.4...v0.1.5) (2026-09-09)


### Features

* **parser:** close the common Mermaid syntax gaps ([#37](https://github.com/zkrebbekx/go-mermaid/issues/37)) ([a341f30](https://github.com/zkrebbekx/go-mermaid/commit/a341f300319691c7176f30a71c20ef0c296c4a36))
* **state:** keep nested machines, notes and pseudostates ([#34](https://github.com/zkrebbekx/go-mermaid/issues/34)) ([0f691fe](https://github.com/zkrebbekx/go-mermaid/commit/0f691fea3a824527ff647a9ebef10b2653d11570))
* **svgutil:** measure text with the font the SVG asks for ([#32](https://github.com/zkrebbekx/go-mermaid/issues/32)) ([1ce9264](https://github.com/zkrebbekx/go-mermaid/commit/1ce926414e23ccf95d3866293678db62093ff49f))


### Bug Fixes

* **class,er,requirement:** draw the content the parsers already read ([#35](https://github.com/zkrebbekx/go-mermaid/issues/35)) ([34fde31](https://github.com/zkrebbekx/go-mermaid/commit/34fde311a7d6ae9d60f33dd21d84a02174ede74a))
* **layout:** route elbows through the gap and keep subgraphs together ([#39](https://github.com/zkrebbekx/go-mermaid/issues/39)) ([e0e21db](https://github.com/zkrebbekx/go-mermaid/commit/e0e21db5f089f920173146cde5bc2a80a9c06fa2))
* **render:** keep notes, frames and wide titles on the canvas ([#31](https://github.com/zkrebbekx/go-mermaid/issues/31)) ([181b031](https://github.com/zkrebbekx/go-mermaid/commit/181b0314e33b7efcee41dcbefbbc771b48e9141e))
* stop inventing content from unrecognized syntax ([#36](https://github.com/zkrebbekx/go-mermaid/issues/36)) ([5858046](https://github.com/zkrebbekx/go-mermaid/commit/58580465315df3dc29209bf3e9b56cd3a76efce3))

## [0.1.4](https://github.com/zkrebbekx/go-mermaid/compare/v0.1.3...v0.1.4) (2026-09-08)


### Bug Fixes

* **layout:** keep parallel edge labels apart and point reversed edges at their target ([#29](https://github.com/zkrebbekx/go-mermaid/issues/29)) ([a2fbfeb](https://github.com/zkrebbekx/go-mermaid/commit/a2fbfeb81b8ae35d758879b6ec52f7216e21c055)), closes [#27](https://github.com/zkrebbekx/go-mermaid/issues/27)

## [0.1.3](https://github.com/zkrebbekx/go-mermaid/compare/v0.1.2...v0.1.3) (2026-06-14)


### Bug Fixes

* use exact env-var form for homebrew cask token ([#17](https://github.com/zkrebbekx/go-mermaid/issues/17)) ([506fc32](https://github.com/zkrebbekx/go-mermaid/commit/506fc3299c53d3f36b1482eb3c01677fd629d8c7))

## [0.1.2](https://github.com/zkrebbekx/go-mermaid/compare/v0.1.1...v0.1.2) (2026-06-14)


### Bug Fixes

* use a valid template function for the homebrew cask token ([#15](https://github.com/zkrebbekx/go-mermaid/issues/15)) ([9697414](https://github.com/zkrebbekx/go-mermaid/commit/96974143a349320029c7d70ef379199e8fc1bcb0))

## [0.1.1](https://github.com/zkrebbekx/go-mermaid/compare/v0.1.0...v0.1.1) (2026-06-14)


### Bug Fixes

* build docker image via legacy dockers config ([#13](https://github.com/zkrebbekx/go-mermaid/issues/13)) ([f76643e](https://github.com/zkrebbekx/go-mermaid/commit/f76643e2d0c0045c1fd0589cd0b06ee2c452a275))

## 0.1.0 (2026-06-14)


### Features

* add Docker image and Homebrew cask to releases ([#11](https://github.com/zkrebbekx/go-mermaid/issues/11)) ([705eee2](https://github.com/zkrebbekx/go-mermaid/commit/705eee2ead8af2890a7480f25eef8ff27dd256c8))
* add forest and base themes ([0a1b0e3](https://github.com/zkrebbekx/go-mermaid/commit/0a1b0e3c6a9859ea0e8702332583f6b14c930da1))
* add streaming RenderTo(w, src, opts) ([cb0b7eb](https://github.com/zkrebbekx/go-mermaid/commit/cb0b7ebd74953d69d92e1cf3d9f193ec2fddf4be))
* background behind flowchart edge labels for readability ([a4a4a52](https://github.com/zkrebbekx/go-mermaid/commit/a4a4a528cb81911ccd81565fe71a40d47f3bdb38))
* block-beta diagram type ([c65a8b5](https://github.com/zkrebbekx/go-mermaid/commit/c65a8b54a78e68d37c8381fafaf0d2aeb7b04d3c))
* C4 context diagram type ([a3cdb3f](https://github.com/zkrebbekx/go-mermaid/commit/a3cdb3f54e5c120a6be9da74405dd84bc5a18e96))
* class diagram type ([009434f](https://github.com/zkrebbekx/go-mermaid/commit/009434f5bff18441f331d6fff72bc38a6d579cbf))
* CLI -list-themes and -list-types ([c1ab907](https://github.com/zkrebbekx/go-mermaid/commit/c1ab907dc3d8053813354b910482ec3d2b71bd6f))
* CLI serve mode (HTTP render endpoint) ([f28a5ad](https://github.com/zkrebbekx/go-mermaid/commit/f28a5adce96b9aeda2d0b11a00801444c8d0f132))
* CLI version flag and batch rendering ([0b7fb17](https://github.com/zkrebbekx/go-mermaid/commit/0b7fb176e7905a0219c39d165f00a6e0bd860776))
* clickable node links (click ID href URL) ([024d2ce](https://github.com/zkrebbekx/go-mermaid/commit/024d2cefae77b5a77b31efd56374710b596b7ad5))
* configurable background (WithBackground, WithTransparentBackground) ([72c577f](https://github.com/zkrebbekx/go-mermaid/commit/72c577f111b4582d9153993f43038b83c37da807))
* custom theme registration (WithCustomTheme) ([d1e6036](https://github.com/zkrebbekx/go-mermaid/commit/d1e6036c7eb1c57e9648ed519b3a8e962e92b809))
* entity-relationship diagram type ([33903be](https://github.com/zkrebbekx/go-mermaid/commit/33903beb7995579a515baaa9a110607e49e4ebf7))
* flowchart styling (classDef, class, style, :::) ([864cfc3](https://github.com/zkrebbekx/go-mermaid/commit/864cfc3ec58013cfd8939312bb33ddd0b747df5d))
* flowchart subgraphs ([6a1c4d9](https://github.com/zkrebbekx/go-mermaid/commit/6a1c4d9e6940efdfba57a6a16040c5d5b5a2533c))
* font-metric label sizing; rename options test ([b80ab13](https://github.com/zkrebbekx/go-mermaid/commit/b80ab1371c577cd1de8a6e6da0ae232436ecb54a))
* front-matter title support across diagram types ([960e883](https://github.com/zkrebbekx/go-mermaid/commit/960e8836d51019fcbccc01da5745562fc8aed332))
* gantt chart diagram type ([5f2632d](https://github.com/zkrebbekx/go-mermaid/commit/5f2632de2fdf3e37bea716e00397bf6920b9b4ec))
* gitGraph diagram type ([9e26875](https://github.com/zkrebbekx/go-mermaid/commit/9e2687536c88fe7c9065384c4a3b0a7fbf5148ad))
* kanban diagram type ([851faff](https://github.com/zkrebbekx/go-mermaid/commit/851faff9cb3ca19138e3a60720063e79623ad0ff))
* middle-form flowchart edge labels ([f7436b9](https://github.com/zkrebbekx/go-mermaid/commit/f7436b9db569778ee0d3804812fae9c71414858a))
* mindmap diagram type ([bedece0](https://github.com/zkrebbekx/go-mermaid/commit/bedece0ee453d94e5113034a97b22feb8458cb35))
* more flowchart node shapes ([fef00c0](https://github.com/zkrebbekx/go-mermaid/commit/fef00c0dcf1dfa470d0841dbfd02821d0098f795))
* multi-diagram architecture and sequence diagrams ([4204569](https://github.com/zkrebbekx/go-mermaid/commit/42045696a90f602f7a31b7bf5a0146ce5b974176))
* multi-line labels via &lt;br&gt; and newlines ([3e64878](https://github.com/zkrebbekx/go-mermaid/commit/3e64878ca49aa75e5cf101cd6461bbb99d60cca6))
* optional curved flowchart edges ([4d098c5](https://github.com/zkrebbekx/go-mermaid/commit/4d098c51940512f5dc08160bc713994641ef2d4e))
* orthogonal (right-angle) edge routing for flowcharts ([fa9865d](https://github.com/zkrebbekx/go-mermaid/commit/fa9865d9b7cf1ca0e405fbcb111cba7c98435715))
* packet-beta diagram type + fix beta-header parsing ([7425685](https://github.com/zkrebbekx/go-mermaid/commit/7425685b7233192dc098938870d16aae93b5dec1))
* pie chart diagram type ([88cbd7e](https://github.com/zkrebbekx/go-mermaid/commit/88cbd7e6fa87e24e95bf1a8f4f10d8fc020da730))
* PNG output via raster subpackage ([f871b22](https://github.com/zkrebbekx/go-mermaid/commit/f871b225bc291082ab1dd818e1aca6ec8be78aa8))
* PNG over HTTP server + document PNG everywhere ([aaf9426](https://github.com/zkrebbekx/go-mermaid/commit/aaf942692194157d14d522fd2825b6b2135f38b4))
* proper Sugiyama layout for flowcharts ([1e6a39a](https://github.com/zkrebbekx/go-mermaid/commit/1e6a39a96e73002339e3b0b71dbefb5cac5a00ed))
* pure-Go Mermaid flowchart renderer (v0) ([08238d2](https://github.com/zkrebbekx/go-mermaid/commit/08238d2f42f1ed89f612c060eabc26c8d4df541e))
* quadrant chart diagram type ([20ffa28](https://github.com/zkrebbekx/go-mermaid/commit/20ffa28aefe210c09534c0c2a6f868f819e9f0f8))
* radar-beta diagram type ([f36059b](https://github.com/zkrebbekx/go-mermaid/commit/f36059b24398fab9a1d44fef74ab6cc038f9823d))
* real crow's-foot notation for ER relationships ([ce779aa](https://github.com/zkrebbekx/go-mermaid/commit/ce779aa91cfe66cd04af4e14bb4d6e852e1ba364))
* requirement and sankey diagram types + doc refresh ([db576b2](https://github.com/zkrebbekx/go-mermaid/commit/db576b2e3115d63aab49247e04ec4497d7078f53))
* requirement diagram type ([eb69f27](https://github.com/zkrebbekx/go-mermaid/commit/eb69f27534d9f875a057402632e387265c58da9e))
* sequence autonumber ([6e4c12f](https://github.com/zkrebbekx/go-mermaid/commit/6e4c12f4bf68ddc1697cbac71cc00f3718c02126))
* sequence diagram notes and activations ([4f3c839](https://github.com/zkrebbekx/go-mermaid/commit/4f3c839e86e0c2a2c2a9bdbdd9d00b538ebf660c))
* sequence loop/alt/opt/par frames ([c986831](https://github.com/zkrebbekx/go-mermaid/commit/c986831f593ef0e36cc6d6877a9b8e03efb8f853))
* state diagram type (stateDiagram-v2) ([0e5d724](https://github.com/zkrebbekx/go-mermaid/commit/0e5d7248f640fe581e0dd19e5a362fc9aefead0b))
* support ; statement separators in flowcharts ([3247958](https://github.com/zkrebbekx/go-mermaid/commit/3247958d71956978a2ab26a862d53a4560b56e8c))
* SVG accessibility (role, title, desc) ([494a38c](https://github.com/zkrebbekx/go-mermaid/commit/494a38c54d8807d220250c6a6cbf26ef5a49f577))
* timeline diagram type ([457056c](https://github.com/zkrebbekx/go-mermaid/commit/457056c799081f9c6bcd77d044cbfa102f2f7204))
* user journey diagram type ([663db12](https://github.com/zkrebbekx/go-mermaid/commit/663db129b1a36ee2bfc56dac8eaae851af53b46a))
* xychart-beta diagram type (bar/line charts) ([a8e22ed](https://github.com/zkrebbekx/go-mermaid/commit/a8e22ed9f4257232db01041d5acea4542c6db8c0))


### Bug Fixes

* address pre-release code review findings ([#12](https://github.com/zkrebbekx/go-mermaid/issues/12)) ([74a7161](https://github.com/zkrebbekx/go-mermaid/commit/74a71616ecc84bb06e079fbeb311952204c7dfc3))
* avoid shadowing min/max builtins in gantt.Bounds ([e0dda33](https://github.com/zkrebbekx/go-mermaid/commit/e0dda33b3bf904f3909d21e824933a0c6258dd30))
* correct edge routing, arrowhead visibility, and label placement ([99b3ded](https://github.com/zkrebbekx/go-mermaid/commit/99b3ded7f7388ac7edd9f399a73b722cbca06bca))
* fit PNG text to the layout-reserved width ([ab95b1f](https://github.com/zkrebbekx/go-mermaid/commit/ab95b1f97641f8a7f03b8dad5ba073c6ebde2e47))
* honor group transform when drawing PNG text ([58c9492](https://github.com/zkrebbekx/go-mermaid/commit/58c9492042c05f0650b0fc708f5e02cd8fe85ddb))
* place relationship labels at the edge midpoint, more rank spacing ([293c8b0](https://github.com/zkrebbekx/go-mermaid/commit/293c8b0f84734066ec81a6f54a7cc35963ac3fcb))
* render text in PNG output (oksvg ignores &lt;text&gt;) ([c4447b2](https://github.com/zkrebbekx/go-mermaid/commit/c4447b2c352a9d5ded642806b42374ad3faf6076))
* resolve golangci-lint findings ([55009d0](https://github.com/zkrebbekx/go-mermaid/commit/55009d0cd656c93356532cd5b8af3afb08ba9a24))
* synthesize arrowheads in PNG output ([821131a](https://github.com/zkrebbekx/go-mermaid/commit/821131af6e4805429ed840a64a9493041f9b6c87))
* unused testing.T param in fuzz targets (revive) ([5af9611](https://github.com/zkrebbekx/go-mermaid/commit/5af9611a573c7a74eec6ad76a0f4dcba0abf6a4b))
* visual polish — parallel edges, cylinder shape, quadrant labels ([#9](https://github.com/zkrebbekx/go-mermaid/issues/9)) ([d38e4ae](https://github.com/zkrebbekx/go-mermaid/commit/d38e4ae338be5e878b49bad523d92069712b5501))
