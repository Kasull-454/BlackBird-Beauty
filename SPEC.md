# BlackBird Beauty — specifiche

**BlackBird Beauty** — *Combina pacchetti icone*. Permette di scegliere parti di più set di icone e
crearne uno nuovo, in versione chiara e scura. Per esempio:

- le cartelle da BeautyLine, più cartelle aggiuntive composte dalle sue con un'azione o un'app sopra;
- le azioni da Papirus;
- le app da Kora, con Breeze di riserva.

Sostituisce **Beauty BlackBird**: stesso progetto, rinominato. Il generatore a gradiente nello stile
BeautySolar resta come modulo, per completare le icone che mancano a un set (§9). Le vecchie
specifiche del generatore sono in [`SPEC-generatore.md`](SPEC-generatore.md).

| | |
|---|---|
| Nome | BlackBird Beauty |
| Descrizione | Combina pacchetti icone |
| Pacchetto e comando | `sic-blackbird-beauty` |
| Configurazione | `~/.config/sic-blackbird-beauty/` |

Installandolo si toglie l'app `sic-blackbird` (programma e voce di menu). Il tema Beauty BlackBird
già generato resta, e si può usare come set.

## 1. Cosa c'è sul PC oggi

I set installati e i loro contesti, letti dai loro `index.theme`:

| Set | Varianti | Note |
|---|---|---|
| Breeze | `breeze`, `breeze-dark` | 88 MB l'una; contesti completi; segue lo schema di colori |
| Papirus | `Papirus`, `Papirus-Dark`, `Papirus-Light` | 377 MB; le varianti rimandano con link alle cartelle di `Papirus`; 43.444 file e circa altrettanti alias |
| Klassy | `klassy`, `klassy-dark` | solo azioni, cartelle e poche app |
| Slot (6 set) | scuri e chiari | scrivono il contesto `Aplications` (sbagliato) |
| BeautySolar, BeautyBeam, Nordic-Slot | solo scuri | |
| Adwaita, Oxygen, hicolor | | |

**Kora e BeautyLine non sono installati.** L'app apre la finestra di KDE "Scarica nuove icone"
(`knewstuff-dialog6 icons.knsrc`) per installarli; non li scarica da sé.

## 2. I concetti

- **Set**: una famiglia di temi di icone con le sue **varianti** chiara e scura, per esempio
  Papirus = `Papirus-Light` + `Papirus-Dark`.
- **Contesto**: il tipo di icona, come i set lo dichiarano:

  | Contesto | Esempi |
  |---|---|
  | App | Applications |
  | Azioni | Actions |
  | Cartelle | Places |
  | Tipi di file | MimeTypes |
  | Dispositivi | Devices |
  | Stato | Status |
  | Categorie | Categories |
  | Emblemi | Emblems |
  | Emoticon | Emotes |
  | Animazioni | Animations |

- **Ricetta**: il pacchetto che si crea. Ha un nome e:
  - per ogni contesto, un **set principale** e dei **set di riserva** in ordine, per esempio
    App: Kora → Breeze;
  - le **scelte per singola icona**, che vincono su tutto;
  - le **cartelle composte** (§7);
  - un **set base** per tutto quello che resta, di solito Breeze.
- **Pacchetto**: quello che la ricetta genera, due temi di icone veri e propri, chiaro e scuro (§6).

Le ricette si salvano. Se ne possono tenere più d'una, per esempio una per ogni prova.

## 3. Set e varianti

- L'app raggruppa i temi installati in set dal nome:
  - suffissi `-dark`/`-Dark`/`_dark`, `-light`/`-Light`;
  - `Breeze` / `Breeze Dark`;
  - in più il campo `Inherits`, che di solito punta al Breeze giusto.
- Per ogni set mostra quale variante usa nel pacchetto chiaro e quale nello scuro, e si può cambiare.
- Un set che esiste in una sola variante, come BeautyLine o BeautySolar che sono solo scuri, si usa
  per entrambi i pacchetti. L'app segnala che in quello chiaro le sue icone potrebbero avere poco
  contrasto.
- I temi generati dall'app stessa non compaiono tra i set, salvo il vecchio Beauty BlackBird.

## 4. I contesti

- Il contesto di ogni cartella di un set si legge dal suo `Context=` nell'`index.theme`.
- Se manca o è scritto male (`Aplications`), lo si ricava dal nome della cartella (`apps`,
  `actions`, `places`…).
- Le cartelle di icone di un set si conservano con i loro attributi: `Size`, `Scale`, `Type`,
  `MinSize`, `MaxSize`, `Threshold`.

## 5. La risoluzione: da quale set viene ogni icona

Per ogni variante (chiara, scura) e per ogni contesto:

1. L'insieme dei nomi di icona è l'unione di quelli che hanno i set del contesto (principale e
   riserve), nel loro contesto.
2. Ogni nome viene dal **primo set dell'ordine** che ce l'ha. Una **scelta per singola icona** lo
   sostituisce con quello di un altro set, anche fuori dall'ordine.
3. Di quel set si prendono **tutte le misure** dell'icona (16, 22, 32, 48, scalabile…), per non
   mischiare due disegni alle varie dimensioni.
4. Un nome si risolve in un solo contesto. Se due contesti danno lo stesso nome, vince il primo di
   quest'ordine, e l'app lo segnala:

   App → Cartelle → Tipi di file → Dispositivi → Stato → Azioni → Categorie → Emblemi → Emoticon → Animazioni.
5. Quello che nessun set della ricetta ha, il pacchetto lo eredita dal **set base** tramite
   `Inherits`, senza copiarlo.

Le riserve di un contesto (Kora → Breeze) si copiano davvero nel pacchetto: così le app di Breeze ci
sono anche se il set base è un altro.

## 6. L'uscita: il pacchetto chiaro e scuro

- Due temi in `~/.local/share/icons`: `<Nome>-Light` e `<Nome>-Dark`, con `Name=<Nome> Light` e
  `Name=<Nome> Dark`.
- **Copie dei file**: il pacchetto non dipende dai set e si può spostare o archiviare.
  - I collegamenti che escono dal set (come quelli di `Papirus-Dark` verso `Papirus`) si risolvono
    copiando il file.
  - Gli **alias interni** (`firefox-2.svg → firefox.svg`) restano collegamenti relativi dentro il
    pacchetto, a un file copiato una volta sola.
  - Prima di generare, l'app mostra quanto peserà.
- Le cartelle di icone dentro il pacchetto sono `<contesto>/<set>/<cartella del set>`, per esempio
  `apps/kora/scalable` o `actions/Papirus/22x22`. L'`index.theme` le elenca con i loro attributi.
- `Inherits`: la variante chiara del set base più `hicolor` nel pacchetto chiaro, la scura in quello
  scuro.
- `FollowsColorScheme=true`, per le icone di Breeze e Papirus che seguono lo schema di colori di KDE.
- Un file `CREDITS.md` nel pacchetto elenca i set usati, con autori e licenze; le loro licenze si
  copiano accanto.
- "Genera" riscrive il pacchetto da capo. Un pulsante lo attiva come tema di icone del sistema, nella
  variante adatta allo schema di colori in uso.
- Uso personale: i set hanno licenze diverse (GPL e altre), e qualche autore, come quello di
  BeautySolar, chiede di non ripubblicare con un altro nome. L'app non pubblica nulla.

## 7. Cartelle composte

Cartelle in più, composte dalle cartelle del set scelto:

- **base**: un'icona di cartella del set delle Cartelle (`folder`, o una sua variante di colore);
- **emblema**: un'icona di qualsiasi contesto e set, per esempio un'azione di Papirus o l'app Blender di
  Kora;
- **posizione**: al centro o in basso a destra, con la scala regolabile;
- **resa dell'emblema**: com'è, oppure in un solo colore preso dalla cartella;
- **nome**:
  - proposto tra quelli di cartella che Breeze e Papirus conoscono e che il set non ha
    (`folder-blender`, `folder-docker`, `folder-database`…);
  - oppure scritto a mano.

L'icona è un SVG che contiene i due disegni, con gli identificativi rinominati perché non si
scontrino. Se uno dei due è un'immagine bitmap, la si incorpora. Si genera nelle due varianti e in
tutte le misure della cartella base.

## 8. Interfaccia (stile SiC-tty, come Beauty BlackBird)

- **A sinistra, la ricetta**: nome, set base e l'elenco dei contesti. Ogni contesto mostra i suoi set
  in ordine, come etichette da aggiungere, togliere e riordinare.
- **Al centro, l'anteprima** del contesto scelto:
  - griglia delle icone come le risolve la ricetta, con un segno del set da cui viene ciascuna;
  - ricerca e filtri (solo le scelte a mano, solo le app installate, solo quelle in conflitto);
  - interruttore Chiaro / Scuro, che mostra le icone sullo sfondo e nella variante giusti.
- **A destra, l'icona selezionata**: tutte le alternative che i set installati hanno per quel nome,
  come tessere. Cliccarne una è la scelta per quella singola icona; "Ripristina" la toglie.
- **In alto**: "Genera" (col peso stimato), "Scarica set" (la finestra di KDE), impostazioni.
- Un'**anteprima "scrivania"**, da aggiungere: un pannello finto con cartelle, azioni di una barra
  degli strumenti e app, per vedere l'insieme.
- **Impostazioni** come ora: Generale (cartella dei pacchetti, attivazione), Aspetto (pulsanti della
  finestra), Informazioni (crediti).

## 9. Il generatore (da Beauty BlackBird)

Facoltativo, per il contesto App: "Completa le app mancanti". Per le app installate che nessun set
della ricetta disegna, genera un'icona nello stile a gradiente di BeautySolar, come fa oggi Beauty
BlackBird. Le scelte sono quelle di oggi: simbolo dall'originale o da un set, tavolozza, sfondo,
scala.

Resta da fare, come prima: dare un nome alle app che dichiarano l'icona come file (copie locali dei
`.desktop`).

## 10. Prestazioni

- I set si indicizzano una volta, con una cache dei nomi e dei contesti in `~/.cache/sic-blackbird-beauty/`.
- Le anteprime si disegnano solo per le icone visibili. Gli SVG si leggono alla misura che serve,
  con al massimo 4 processi ImageMagick insieme: la lezione dei 24 GB di Cabochon.
- La generazione copia i file in parallelo e mostra l'avanzamento.

## 11. Fasi

1. **Ricetta e pacchetto**:
   - set e varianti;
   - contesti con principale e riserve;
   - risoluzione e generazione chiaro/scuro a copie;
   - anteprima per contesto con l'interruttore chiaro/scuro;
   - "Scarica set".
2. **Scelte per singola icona**: pannello delle alternative, filtri, conflitti.
3. **Cartelle composte.**
4. **Generatore** per le app mancanti, e i nomi per le icone dichiarate come file.

Ogni fase si chiude con i test senza finestra, un pacchetto di prova e una prova a mano.
