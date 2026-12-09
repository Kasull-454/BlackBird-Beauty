# BlackBird Beauty

*Combina pacchetti icone.* Si scelgono parti di più set di icone e se ne crea uno nuovo, in versione
chiara e scura. Le specifiche sono in [`../SPEC.md`](../SPEC.md).

Pacchetto e comando: `sic-blackbird-beauty`. Impostazioni in `~/.config/sic-blackbird-beauty/state.json`.

## Come si usa

- **A sinistra, la ricetta**:
  - il nome del pacchetto;
  - i **contesti** (App, Cartelle, Tipi di file, Dispositivi, Stato, Azioni, Categorie, Emblemi,
    Emoticon, Animazioni), ognuno con i set da cui prende le icone e quante ne copia.
- **Al centro, l'anteprima** del contesto scelto. Ogni icona porta il nome del set da cui viene;
  l'interruttore sole/luna mostra il pacchetto chiaro o scuro.
- **A destra**:
  - i set del contesto, in ordine: si aggiungono, si tolgono e si spostano. Ogni icona viene dal
    primo set che ce l'ha;
  - l'icona selezionata, chiara e scura, e **"Prendila da"**: la stessa icona in tutti i set che
    ce l'hanno. Cliccarne una la prende da quel set, sopra l'ordine (**scelta a mano**, segnata da
    un pallino); *Ripristina* la riporta all'ordine.
- **Filtri** sopra la griglia: Tutte, Scelte a mano, App installate (solo le icone che chiedono le
  app del menu) e In conflitto (le icone che due contesti danno con lo stesso nome).
- **Genera · peso** scrive due temi in `~/.local/share/icons`: `<Nome>-Light` e `<Nome>-Dark`.
  - Sono file copiati, con gli alias tenuti come collegamenti dentro il pacchetto.
  - C'è un `CREDITS.md` con i set usati e le loro licenze.
  - BlackBird Beauty non scrive mai sopra una cartella che non ha creato.
- **Scarica set** apre la finestra di KDE per installarne altri (Kora, BeautyLine…); quando si
  chiude, i set si rileggono.
- In **Impostazioni → Generale** si attiva il pacchetto chiaro o scuro come tema di icone del sistema.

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
