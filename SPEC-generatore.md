# Beauty BlackBird — specifiche

Beauty BlackBird è una piccola app (Go + MyGo, nello stile di SiC-tty) che completa il tema di
icone **BeautySolar** con le icone che gli mancano. Le disegna nel suo stile, a gradiente, a
partire dalle icone originali, da un altro set di icone o da un file scelto. Le scrive in un tema a
parte, anch'esso chiamato **Beauty BlackBird**, che eredita BeautySolar.

- Nome dell'app e del tema: **Beauty BlackBird**.
- Pacchetto e comando: `sic-blackbird`.
- Configurazione: `~/.config/sic-blackbird/`.

## 1. Lo stile di BeautySolar (misurato sul tema installato)

Il tema è in `~/.local/share/icons/BeautySolar` (GPL-3, di Sajjad Abdollahzadeh), circa 61 MB.

| Contesto | Icone | Come sono fatte |
|---|---|---|
| `apps/scalable` | 8622 (2087 file, il resto link) | duotone: una forma al **40% di opacità** dietro il simbolo pieno |
| `places/48` | 369 | la cartella in duotone, con il simbolo-emblema sopra |
| `mimetypes/scalable` | 1296 | il foglio con l'angolo piegato acceso, il corpo al 40%, l'emblema sopra |
| `actions`, `devices` | 3036 + 1062 | fuori da queste specifiche |

**Le app:**
- 1726 file su 2087 hanno il livello al 40%. Lo sfondo è un cerchio, un quadrato arrotondato o un
  pezzo del simbolo stesso.
- Nessuna piastrella scura: lo sfondo scuro lo dà il pannello.
- **Un gradiente lineare diagonale per icona** (6017 lineari, solo 54 radiali). Va da in alto a
  destra a in basso a sinistra, in coordinate assolute (`gradientUnits="userSpaceOnUse"`).
  L'80% dei file usa una sola tavolozza.
- Le tavolozze sono un insieme fisso. Le più usate, con quante icone le usano:

  | Icone | Gradiente |
  |---|---|
  | 359 | `#5570FF → #4DD3FF` |
  | 212 | `#FD5900 → #FFDE00` |
  | 195 | `#02AA93 → #67FF80` |
  | 148 | `#F9D423 → #FF4E50 → #8A2387` |
  | 131 | `#5558FF → #00C0FF` |
  | 112 | `#A93AFF → #FF81FF` |
  | 112 | `#00B59C → #9CFFAC` |
  | 112 | `#FDA700 → #FFDE00` |
  | 82 | `#FE7970 → #DC3282` |
  | 82 | `#DC18FC → #8E1EFF` |
  | 49 | `#FE0F7C → #DF0066` |
  | 49 | `#FD2E00 → #FF9900` |
  | 46 | `#0072FF → #00E5A1` |
  | 38 | `#FD3A84 → #FFA68D` |

  Più qualche gradiente a più colori, come quello di Krita (`#FFC700 → #FF49AB → #BA49FF →
  #5849FF → #1EFFD6 → #00FFFF`).
- Area di disegno: 24 (644 file), 64 (367), 128 (363), 32 (338).
- Il simbolo occupa più o meno il quadrato 6–122 su 128.
- Qualche marchio (Slack, Figma) tiene i propri colori.

L'app **legge** questi dati dal tema installato all'avvio (tavolozze, basi di cartella e foglio):
non li porta con sé.

## 2. Cosa manca (su questo PC, oggi)

- **App**:
  - 227 app nel menu, **160 senza icona BeautySolar**;
  - 117 la dichiarano per nome e 43 come file (AppImage, distrobox…);
  - per le 117 per nome, BeautyBeam ha una monocromatica per 27 e Papirus un'icona per 19.
- **Cartelle**: delle 230 icone di cartella di Breeze, a BeautySolar ne mancano 97, metà circa
  `-symbolic`. Per esempio `folder-blender`, `folder-database`, `folder-docker`, `folder-black`,
  `folder-cyan`.
- **Tipi di file**: dei 1109 tipi MIME del sistema, 483 hanno l'icona propria in BeautySolar e
  617 hanno solo quella generica del loro gruppo (`text-x-generic`, `image-x-generic`…). 9 non
  hanno nulla.

## 3. Cosa fa

1. **Trova le icone mancanti**: quelle che il tema chiede (app del menu, cartelle note, tipi MIME
   del sistema) e che né BeautySolar né i temi da cui eredita in stile hanno. I temi Beauty
   BlackBird già scritti sono esclusi dalla ricerca: le icone non si generano da se stesse.
2. **Sceglie la sorgente del simbolo**, in quest'ordine e regolabile:
   1. la monocromatica dell'app (`<nome>-symbolic` sua, non di un tema);
   2. la monocromatica di un set scelto (BeautyBeam, Papirus, …);
   3. il profilo ricavato dall'icona a colori (originale o di un set);
   4. a mano, per la singola icona: un'altra icona del sistema o un file.
3. **Disegna l'icona** come SVG vettoriale nello stile del contesto (§4).
4. **La scrive nel tema** Beauty BlackBird (§5).
5. **Dà un nome alle icone dichiarate come file** (§6).

## 4. Il disegno

Tutto vettoriale: il simbolo è il profilo ricalcato in percorsi SVG, come in Cabochon. Niente
immagini incorporate, salvo per i marchi tenuti a colori.

**Tavolozza:**
- scelta in automatico tra quelle di BeautySolar, la più vicina alla tinta prevalente dell'icona
  originale (in OKLCH, pesata sul croma). Per le icone grigie, una fissa ricavata dal nome;
- oppure scelta a mano;
- il gradiente va nella stessa direzione di BeautySolar.

**App:**
- simbolo pieno a gradiente, centrato nel quadrato 6–122 su 128;
- dietro, una forma al 40% con lo stesso gradiente:
  - automatica: cerchio per i simboli tondeggianti, quadrato arrotondato per gli altri;
  - oppure scelta: cerchio, quadrato arrotondato, nessuna;
- scala del simbolo regolabile (100% = come le icone di BeautySolar);
- opzione "a colori" per i marchi: l'icona originale, ricolorata o no.

**Cartelle:**
- la base è la `folder.svg` di BeautySolar, con la sua tavolozza o un'altra;
- sopra, l'emblema ricavato dalla `-symbolic` corrispondente (`folder-blender-symbolic`…) o dal
  disegno al centro della cartella di Breeze;
- le varianti di colore (`folder-cyan`, `folder-black`…) ricolorano la base;
- le `-symbolic` mancanti si possono saltare: il pannello le prende da Breeze.

**Tipi di file:**
- la base è il foglio della generica del gruppo in BeautySolar (`text-x-generic`,
  `image-x-generic`…);
- sopra, l'emblema dalla `-symbolic` del tipo, o dal simbolo dell'app che lo apre;
- per i tipi senza un emblema adatto, nessuna icona: resta la generica, che è già BeautySolar.

## 5. L'uscita: il tema Beauty BlackBird

- Cartella `~/.local/share/icons/Beauty-BlackBird`, con `Name=Beauty BlackBird` e
  `Inherits=BeautySolar,breeze,hicolor`.
- Cartelle interne: `apps/scalable`, `places/scalable`, `mimetypes/scalable`.
- Contiene **solo** le icone generate. Le altre le dà BeautySolar per eredità, quindi il tema
  originale non si tocca e i suoi aggiornamenti non cancellano nulla.
- Lo si sceglie in Impostazioni di sistema → Colori e temi → Icone (l'app può offrirsi di farlo).
- "Genera tutto" riscrive il tema da capo; "Genera questa" aggiorna una sola icona.
- Uso personale: BeautySolar è GPL-3 e l'autore chiede di non ripubblicarlo con un altro nome.
  Beauty BlackBird non ne copia i file e non è pensato per essere distribuito.

## 6. Icone dichiarate come file

Per le app che dichiarano l'icona come file (`Icon=/percorso/icona.png`):
- l'app scrive una copia del loro `.desktop` in `~/.local/share/applications`, con lo stesso nome
  così ha la precedenza, e con `Icon=blackbird-<slug>`;
- se il `.desktop` è già lì, lo modifica tenendone una copia;
- segna l'icona di prima in una chiave `X-BlackBird-Icon`;
- mette l'icona originale anche in `~/.local/share/icons/hicolor` con quel nome, così gli altri
  temi la mostrano ancora;
- un comando "Ripristina" annulla tutto: toglie le copie e rimette le icone di prima;
- dopo, aggiorna la cache del menu (`kbuildsycoca6`).

## 7. Interfaccia (come Cabochon)

- **Schermata iniziale** all'avvio, con le regole generali provate su un'icona di esempio:
  - sorgente del simbolo (originali / da un set + quale);
  - tavolozza (automatica / una fissa);
  - forma di sfondo;
  - scala;
  - quali contesti (app, cartelle, tipi di file).

  **Invio** applica, **Esc** annulla. **Resetta**, accanto a "Genera tutto", la riapre.
- **Griglia** delle icone mancanti, divise per contesto (App / Cartelle / Tipi di file), con
  ricerca e l'anteprima su sfondo scuro e chiaro.
- **Pannello della singola icona**: le stesse scelte delle regole, più la sorgente a mano;
  "Ripristina" la riporta alle regole.
- **Impostazioni** (finestra come quella di SiC-tty):
  - Generale: cartella del tema, ripristino dei `.desktop`;
  - Aspetto: la misura dei pulsanti della finestra S/M/L/XL;
  - Informazioni: crediti a BeautySolar, BeautyLine, BeautyBeam e MyGo.
- Testi in italiano.

## 8. Prestazioni (lezioni di Cabochon)

- SVG rasterizzati alla densità che serve, mai fissa (era la causa dei 24 GB).
- Al massimo 4 processi ImageMagick insieme, con i loro limiti di memoria.
- Al massimo 6 analisi insieme.
- Un tetto morbido alla memoria di Go.
- Le icone generate non tornano mai come sorgenti.
- Obiettivo: sotto 1,5 GB in tutto durante una generazione completa.

## 9. Da Cabochon (nel cestino: si recupera solo il codice)

**Si tiene**, adattato:
- la ricerca di app, icone e temi:
  - la regola che conta come propria solo l'icona di hicolor, pixmaps, Breeze e Adwaita;
  - `InTheme`, la lista dei temi, l'esclusione dei temi generati;
- il caricatore delle immagini con densità calcolata e limiti;
- le maschere, l'estrazione del profilo (monocromatica, piastra, bianco/nero, gruppi di colore,
  contorni, sagoma) e il ricalco in percorsi SVG;
- la tinta prevalente (`TintOf`) e la conversione OKLCH;
- il ricolore a gradiente, per i marchi tenuti a colori;
- la scrittura di un tema con il suo `index.theme`;
- il guscio grafico:
  - palette, finestra arrotondata e pulsanti della finestra in scala;
  - finestra delle impostazioni, schermata iniziale con bozza, Resetta;
  - griglia, ricerca, avanzamento;
- i test senza finestra (schermate e generazione in una cartella di prova).

**Si butta:**
- la gemma Moissanite, i suoi template e i tre preset;
- la piastrella "BeautySolar" di Cabochon, che non corrisponde allo stile vero;
- l'esportazione in tre temi;
- il logo dell'icona generica.

## 10. Fasi

1. App: ricerca, sorgenti, disegno duotone, tema, schermata iniziale, griglia, pannello.
2. Icone dichiarate come file: `.desktop` locali e ripristino.
3. Cartelle: base di BeautySolar più emblema.
4. Tipi di file: foglio più emblema.

Ogni fase si chiude con i test senza finestra, una generazione di prova e una prova a mano.
