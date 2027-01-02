# BlackBird Beauty

*Combina pacchetti icone.* Si scelgono parti di più set di icone e se ne crea uno nuovo, in versione
chiara e scura. Le specifiche sono in [`../SPEC.md`](../SPEC.md).

Pacchetto e comando: `sic-blackbird-beauty`. Impostazioni in `~/.config/sic-blackbird-beauty/state.json`.

## Come si usa

L'interfaccia è [kiriGO](https://github.com/Kasull-454/libchiyuki) (libchiyuki): segue lo schema di
colori, il tema di icone e lo stile di Plasma (Breeze, Darkly o Aurora di Breeze NG).

- **Nella barra laterale, le categorie** (App, Cartelle, Tipi di file, Dispositivi, Stato, Azioni,
  Categorie, Emblemi, Emoticon, Animazioni), ognuna con i set da cui prende le icone e quante ne
  copia. Si riduce alle sole icone; in fondo c'è la cartella dei pacchetti.
- **Nella pagina, la categoria scelta**: la griglia delle sue icone, ognuna con il nome del set da
  cui viene, e sotto i suoi **set in ordine**, che si aggiungono, si tolgono e si spostano. Ogni
  icona viene dal primo set che ce l'ha.
- **Nell'intestazione**: la ricerca al centro; il pacchetto chiaro o scuro, *Scarica set*,
  *Genera · peso* e le impostazioni.
- **Cliccando un'icona** si apre accanto: chiara e scura, e **"Prendila da"**, la stessa icona in
  tutti i set che ce l'hanno. Cliccarne una la prende da quel set, sopra l'ordine (**scelta a
  mano**, segnata da un pallino); *Ripristina* la riporta all'ordine.
- **Filtri** sopra la griglia: Tutte, Scelte a mano, App installate (solo le icone che chiedono le
  app del menu) e In conflitto (le icone che due contesti danno con lo stesso nome).
- **Genera · peso** scrive due temi in `~/.local/share/icons`: `<Nome>-Light` e `<Nome>-Dark`.
  - Sono file copiati, con gli alias tenuti come collegamenti dentro il pacchetto.
  - C'è un `CREDITS.md` con i set usati e le loro licenze.
  - BlackBird Beauty non scrive mai sopra una cartella che non ha creato.
- **Scarica set** apre la finestra di KDE per installarne altri (Kora, BeautyLine…); quando si
  chiude, i set si rileggono.
- In **Impostazioni → Generale** si attiva il pacchetto chiaro o scuro come tema di icone del sistema;
  le impostazioni sono la finestra di kiriGO: **Aspetto** è la sua sezione di serie (stile, colori,
  trasparenza, pulsanti della finestra), che scrive `chiyukiappsrc` per questa app; Chiyuki MakeUp
  sceglie gli stessi valori per tutte le app Chiyuki.

I set sono famiglie di temi con le loro varianti: Papirus = Papirus-Light + Papirus-Dark, Breeze =
breeze + breeze-dark. Quelli che esistono solo scuri valgono per entrambi, con un avviso sul
contrasto nel pacchetto chiaro.

## Struttura

- `internal/pack`: temi installati, set e varianti, contesti, risoluzione della ricetta, scrittura
  dei pacchetti.
- `internal/bb`: il generatore a gradiente nello stile BeautySolar (fase 4).
- `legacy/`: l'interfaccia del generatore di Beauty BlackBird, esclusa dalla compilazione finché non
  torna con la fase 4.

## Voce di menu

`install.sh` scrive una voce di menu essenziale; `packaging/install-launcher.sh` la sostituisce con
quella completa (`packaging/sic-blackbird-beauty.desktop`): nomi e descrizione in italiano, parole
chiave per la ricerca, classe della finestra. Va rilanciato dopo ogni `install.sh`.

## Sviluppo

```bash
go test ./...
SNAP_OUT=/tmp/bbb go test -run TestSnapshots -v .
PACK_OUT=/tmp/packs go test -run TestPack -v ./internal/pack
go tool mygo build && sh build/linux-amd64/install.sh && sh packaging/install-launcher.sh
```
