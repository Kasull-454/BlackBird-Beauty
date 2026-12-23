<p align="center"><img src="app/assets/icons/icon.png" width="128" alt=""></p>

# BlackBird Beauty

*Combina pacchetti icone.* Un'app per KDE Plasma che prende parti di più temi di icone installati e
ne crea uno nuovo, **BlackBird**, in versione chiara e scura.

> [!WARNING]
> **AI slop, per uso personale.** Il codice l'ha scritto quasi tutto un modello di intelligenza
> artificiale, seguendo le mie indicazioni. L'app è fatta per il mio PC (Fedora, KDE Plasma 6), è
> solo in italiano e non ha garanzie: niente supporto, niente roadmap, può cambiare o sparire.
> Se la usi, fallo a tuo rischio.

## Cosa fa

- **Una ricetta per categoria.** Per ognuna (app, cartelle, tipi di file, dispositivi, stato,
  azioni…) scegli uno o più set in ordine: ogni icona viene dal primo set che ce l'ha.
  Esempio: cartelle da BeautyLine, azioni da Papirus, app da Kora e poi Breeze.
- **Scelte a mano.** Per una singola icona puoi prendere la versione di un altro set, sopra l'ordine.
- **Anteprima** chiara e scura, con filtri: scelte a mano, icone delle app installate, conflitti tra
  categorie.
- **Genera** due temi in `~/.local/share/icons`: `BlackBird-Light` e `BlackBird-Dark`.
  - I file sono **copiati**, non collegati ai temi di origine; i duplicati diventano collegamenti
    interni al pacchetto.
  - Ogni pacchetto ha un `CREDITS.md` con i set usati e le loro licenze.
  - Non scrive mai sopra una cartella che non ha creato lui.
- **Scarica set** apre la finestra di KDE per installarne altri.
- **Integrata in KDE Plasma** con [libchiyuki](https://github.com/Kasull-454/libchiyuki):
  - pulsanti della finestra nell'ordine e sui lati scelti in Impostazioni di sistema, con le icone
    del tema;
  - menu dell'app (File, Visualizza, Pacchetto, Aiuto) nel Menu globale di Plasma e nel pulsante
    "menu dell'applicazione" della barra, con le scorciatoie;
  - clic destro sull'intestazione: il menu della finestra di KWin;
  - colore d'accento e icone dell'interfaccia presi da Plasma e dal tema di icone attivo.
- Dalle impostazioni attivi BlackBird come tema di icone del sistema.

## Sui temi combinati

I pacchetti generati contengono icone di altri autori: sono pensati per **uso personale** sul proprio
PC. Ogni tema resta sotto la sua licenza; alcuni autori chiedono di non ripubblicare il loro lavoro
con un altro nome. Prima di condividere un pacchetto BlackBird, controlla le licenze in `CREDITS.md`.

## Installazione

**Fedora 45 o successive**, dal mio COPR
([kasull/chaotic-moissanite](https://copr.fedorainfracloud.org/coprs/kasull/chaotic-moissanite/)),
costruito con [`sic-blackbird-beauty.spec`](sic-blackbird-beauty.spec):

```bash
sudo dnf copr enable kasull/chaotic-moissanite
sudo dnf install sic-blackbird-beauty
```

**Dai sorgenti** (Go 1.27):

```bash
cd app
go tool mygo build && sh build/linux-amd64/install.sh && sh packaging/install-launcher.sh
```

Serve la cartella di [libchiyuki](https://github.com/Kasull-454/libchiyuki) accanto a questa
(`../libchiyuki`), come dice il `replace` in `app/go.mod`. Serve GTK 3 a runtime. Alcune funzioni usano strumenti di Plasma 6 (`knewstuff-dialog6`,
`plasma-changeicons`): senza Plasma l'app funziona, ma quelle voci no.

## Struttura

- `app/` — l'app (Go, [MyGo](https://github.com/egoist/mygo)); dettagli in [`app/README.md`](app/README.md).
- `SPEC.md` — specifiche e fasi del progetto.
- `sic-blackbird-beauty.spec` — lo spec RPM per COPR; `packaging/make-vendor.sh` ne prepara i moduli Go.

Licenza [MIT](LICENSE) per il codice. L'icona è una gemma Moissanite con la sagoma di un SR-71
Blackbird.
