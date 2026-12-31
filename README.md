# Unlimited Aufgaben

Fork von [Vikunja](https://vikunja.io) 2.9.1 für die Aufgabenverwaltung von Unlimited. Änderungen gegenüber dem Original:

- Eigene Gestaltung: `frontend/src/styles/_unlimited.scss`, Schriften und Signet unter `frontend/src/assets`.
- Reservierungen: Eine reservierte Karte ändert nur, wer sie hält. Kommentare bleiben für alle möglich. Freigeben dürfen Inhaber und Projektverwaltung. Code: `pkg/models/unlimited_reservation.go`.
- In die Spalte „Angenommen“ verschiebt nur die Projektverwaltung, Bots nie.
- Die Projektverwaltung darf fremde Kommentare löschen, auch als Bot, außer den Kommentaren einer Reservierung. Code: `pkg/models/unlimited_comments.go`.

Eigene Tabellen gibt es nicht. Eine Reservierung ist ein Kommentar an der Karte, deshalb geht der Wechsel zurück zum Original derselben Version jederzeit.

**Neue Version von Vikunja übernehmen:** `git remote add upstream https://github.com/go-vikunja/vikunja.git`, `git fetch upstream tag v<Version>`, auf dem Branch `unlimited` mergen, Tests in `pkg/models` laufen lassen.

**Image bauen:** Tag `unlimited-<Version>-<Nummer>` pushen, zum Beispiel `unlimited-2.9.1-1`. Das Image liegt danach unter `ghcr.io/myunlimited/unlimited-tasks`.

Die Lizenz bleibt [AGPL-3.0-or-later](LICENSE), die Rechte am Original liegen beim Vikunja-Projekt. Der Name Unlimited, das Signet und die Wortmarke gehören nicht zur Lizenz. Es folgt die README des Originals.

---

<img src="https://vikunja.io/images/vikunja-logo.svg" alt="" style="display: block;width: 50%;margin: 0 auto;" width="50%"/>

[![Build Status](https://github.com/go-vikunja/vikunja/actions/workflows/ci.yml/badge.svg)](https://github.com/go-vikunja/vikunja/actions/workflows/ci.yml)
[![License: AGPL-3.0-or-later](https://img.shields.io/badge/License-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Install](https://img.shields.io/badge/download-v2.9.1-brightgreen.svg)](https://vikunja.io/docs/installing)
[![Docker Pulls](https://img.shields.io/docker/pulls/vikunja/vikunja.svg)](https://hub.docker.com/r/vikunja/vikunja/)
[![OpenAPI Docs](https://img.shields.io/badge/swagger-docs-brightgreen.svg)](https://try.vikunja.io/api/v2/docs)

# Vikunja

> The task manager you actually own. 

If Vikunja is useful to you, please consider [supporting the project](https://vikunja.io/support/). You can [buy a coffee](https://www.buymeacoffee.com/kolaente), [sponsor on GitHub](https://github.com/sponsors/kolaente) or buy [a sticker pack](https://vikunja.io/stickers).
We're also offering [a hosted version of Vikunja](https://vikunja.cloud/) if you want a hassle-free solution for yourself or your team.
If you or your company needs admin panel, audit logs or time tracking, check out [Vikunja Pro](https://vikunja.io/pro/).

> [!NOTE]
> For the development of Vikunja, we're using LLM-Assisted coding tools in various parts of the codebase.
> Most contributions made @tink-bot are built that way.

## Table of contents

- [Security Reports](#security-reports)
- [Features](#features)
- [Docs](#docs)
	- [Roadmap](#roadmap)
- [Contributing](#contributing)
- [License](#license)
	- [Unsplash Images](#unsplash-images)

## Security Reports

If you find any security-related issues you don't want to disclose publicly, please use [the contact information on our website](https://vikunja.io/contact/#security).

## Features

See [the features page](https://vikunja.io/features/) on our website for a more exhaustive list or 
try it on [try.vikunja.io](https://try.vikunja.io)!

## Docs

* [Installing](https://vikunja.io/docs/installing/)
* [Build from source](https://vikunja.io/docs/build-from-sources/)
* [Development setup](https://vikunja.io/docs/development/)
* [Magefile](https://vikunja.io/docs/magefile/)
* [Testing](https://vikunja.io/docs/testing/)

All docs can be found on [the Vikunja home page](https://vikunja.io/docs/).

### Roadmap

See [the roadmap](https://my.vikunja.cloud/share/QFyzYEmEYfSyQfTOmIRSwLUpkFjboaBqQCnaPmWd/auth) (hosted on Vikunja!) for more!

## Contributing

Please check out the contribution guidelines on [the website](https://vikunja.io/docs/development/).

## License

Most of this repository is licensed under [AGPL‑3.0‑or‑later](LICENSE).
The contents of [`desktop/`](desktop/) are licensed under
[GPL‑3.0‑or‑later](desktop/LICENSE).

### Unsplash Images

Background images from Unsplash are distributed under the [Unsplash License](https://unsplash.com/license). The license requires giving credit to the photographer and Unsplash. See [Unsplash’s terms](https://unsplash.com/terms) for more information.
