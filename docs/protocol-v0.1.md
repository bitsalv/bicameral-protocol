# Bicameral Protocol · Specifica di conformità 0.1

Questa specifica definisce il trasporto dati e il replay di uno sciame a grafo fisso con battito condiviso. Il banco di prova è `bin/protocol-replay`. Due repliche che verificano lo stesso insieme di eventi validi devono produrre lo stesso risultato. Ogni agente può avere una voce diversa, perché il suo vicinato e gli eventi che ha ricevuto possono differire.

## Descrittore dello sciame

Un bundle JSON ha due campi, `Manifest` ed `Events`. I nomi sotto corrispondono ai file di esempio in [protocol/testdata](../protocol/testdata).

| Campo | Valore |
|---|---|
| `Version` | `bicameral/0.1` |
| `Seed` | Intero rappresentabile esattamente in JavaScript, in valore assoluto al massimo 2⁵³ − 1 |
| `EpochUnixMS` | Intero positivo Unix in millisecondi, al massimo 2⁵³ − 1 |
| `PeriodMS` | 3.000 + 500 × (primi otto byte dello SHA-256 mod 5), con il seed codificato come int64 big-endian in complemento a due e il prefisso letto come uint64 big-endian |
| `Members` | Da 2 a 64 oggetti con `ID` e `Key`. Gli ID sono univoci e ordinati. Le chiavi pubbliche Ed25519 hanno 32 byte in esadecimale minuscolo e sono distinte |
| `Edges` | Da 1 a 256 coppie non orientate. Ogni coppia ha gli ID in ordine lessicografico. Le coppie sono ordinate per la stringa `A:B` e distinte |

Gli ID degli agenti e le etichette dei simboli usano `[a-z0-9][a-z0-9_-]{0,47}`. L'ID dello sciame (*Mind*) è il digest SHA-256 del seguente array JSON compatto UTF-8. Il quinto elemento è un array di coppie ID e chiave, il sesto è l'array degli archi.

```text
[Version,Seed,EpochUnixMS,PeriodMS,[[ID,Key],...],Edges]
```

Il manifest va concordato in fase di configurazione. Il digest lega gli eventi a quella configurazione. La distribuzione e l'autorizzazione del manifest restano responsabilità dell'operatore in questa versione.

## Eventi

I campi sono `Mind`, `Actor`, `Kind`, `Seq`, `Beat`, `Prev`, `To`, `Label`, `Learned`, `Cut`, `ID` e `Signature`. Per `ID`, `Prev`, `Learned` e le voci di `Cut`, i riferimenti non vuoti sono digest SHA-256 a 32 byte in esadecimale minuscolo.

- **`signal`** consegna un simbolo a un vicino senza consumare la decisione del battito. Il simbolo compare nell'inbox del destinatario. `Cut` è vuoto.
- **`decision`** è la scelta di un agente per un battito. Con `To` valorizzato consegna il simbolo al vicino e ne rende disponibile la traccia per il battito successivo. Con `To`, `Label` e `Learned` vuoti registra un passaggio senza emissione.
- Un'emissione con `Label` conia un simbolo. Il suo ID è l'ID dell'evento che lo conia. Un'emissione con `Learned` inoltra il simbolo di un evento in cui l'agente era parlante o destinatario. `Label` e `Learned` sono mutuamente esclusivi. La sorgente può risalire allo stesso battito o a uno precedente.
- Ogni agente ha una catena con `Seq` a partire da 1. `Prev` è vuoto a 1 e punta al predecessore firmato dello stesso agente a ogni passo successivo. Il battito non decresce lungo la catena. `Beat` è un intero da 0 a 2⁵³ − 1 e `Seq` ha lo stesso massimo. Il battito è calcolato in uso dal tempo trascorso dall'epoca diviso per il periodo, arrotondato per difetto. Il replay verifica la coerenza logica e non attesta l'orario reale di ricezione.
- Un agente può avere più eventi asincroni nello stesso battito e al più una `decision`. Duplicati identici si assorbono. Due eventi distinti per la stessa sequenza dell'agente o due decisioni dello stesso agente per lo stesso battito rendono il bundle non valido.

Per firmare si serializza il seguente array JSON compatto UTF-8, senza spazi, frazioni o newline finale. I campi facoltativi non usati sono stringhe vuote e `Cut` senza riferimenti è `[]`. Le stringhe del corpo provengono dagli alfabeti ASCII sopra e dal nome fisso della versione.

```text
[Version,Mind,Actor,Kind,Seq,Beat,Prev,To,Label,Learned,Cut]
```

`ID` è lo SHA-256 del corpo. `Signature` è la firma Ed25519 degli stessi byte, 64 byte in esadecimale minuscolo.

## Una voce immutabile per decisione

In una decisione, `Cut` elenca in ordine lessicografico gli ID distinti delle emissioni pubbliche che l'agente ha effettivamente ascoltato. Sono ammesse solo decisioni emesse da vicini e con battito **strettamente precedente**. Un `signal` può cambiare ciò che l'agente sa ma non entra in `Cut`. La voce ha come ID lo SHA-256 di `[Version,Mind,Actor,Beat,Cut]`, serializzato con le stesse regole. Per il replay di conformità il punteggio è il conteggio per simbolo nel cut, ordinato per conteggio decrescente e, in caso di parità, per ID crescente.

La presenza di un evento nel bundle non lo aggiunge automaticamente alle voci già firmate. Se una replica apprende in ritardo un evento, può citarlo in una decisione futura. Il cut attesta il punto di vista dichiarato dall'agente. Non dimostra che l'agente abbia incluso tutte le tracce che conosceva.

## Limiti della prima implementazione

Il replay rifiuta firme invalide, dipendenze mancanti, cicli e conflitti. Non sceglie un ramo al posto degli agenti. Le inbox prodotte sono ordinate per ID ai fini della conformità, senza pretendere di ricostruire l'orario di consegna. L'implementazione accetta al massimo 4.096 eventi per bundle e 256 riferimenti per cut.

Il plugin Krabb esistente continua a usare il registro locale della v0.7. Il formato firmato è il primo incremento separato. Restano da collegare a Krabb gli agenti firmatari, la policy per ammettere eventi tardivi in rete e la replica tra host. Il punteggio di conformità non include decadimento, meta-pesi o dissonanza. Queste regole potranno essere specificate sopra il nucleo firmato con vettori propri.

## Riproduzione

```sh
make test
node scripts/protocol_vectors.mjs /tmp/bicameral-vectors
bin/protocol-replay /tmp/bicameral-vectors/base.json > /tmp/replica-a.json
bin/protocol-replay /tmp/bicameral-vectors/reordered.json > /tmp/replica-b.json
cmp /tmp/replica-a.json /tmp/replica-b.json
bin/protocol-replay /tmp/bicameral-vectors/late.json
```

Node è un produttore indipendente di esempi firmati. Le chiavi di esempio sono pubbliche e destinate esclusivamente ai test. Il lettore Go è una sola implementazione del replay. La parità futura tra due implementazioni del replay resta da collaudare.

Il collaudo aggregato è disponibile con `sh scripts/protocol_conformance.sh` dopo la compilazione. [Esito delle prove](../evidence/protocol-v0.1-conformance.txt) · [Regressione live del plugin Krabb](../evidence/protocol-krabb-regression.json)
