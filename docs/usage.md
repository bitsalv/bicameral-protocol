# Bicameral Protocol 0.3 per Krabb

Plugin Go per studiare la trasmissione di meta-pesi attraverso i simboli. [Piano e risultati](../PLAN.md) · [Dati delle prove](../evidence/live.json) · [Arresti](../evidence/emergency.json)

## Esecuzione locale

Servono Go ≥1.25, Make, Krabb 0.1.1 nel PATH e, per gli script, Python 3. La prima compilazione può scaricare le dipendenze vincolate in go.sum. Il collaudo è su macOS arm64. Il supervisore va avviato dalla radice di questo sottoprogetto. Usa il file ../control/STOP del progetto padre. Se esiste, controllare perché è stato attivato prima di ripartire.

```sh
make test
bin/lab serve
```

In un secondo terminale, dalla stessa directory, creare una home di prova Krabb. Nessun servizio di sistema è richiesto.

```sh
export KRABB_HOME="$(mktemp -d)"
krabb plugin install bicameral --source "$PWD/plugin"
krabb bicameral run example -seed=12 -alpha=1 -gamma=0 -rate=0.4
krabb bicameral status example
# A esecuzione conclusa
krabb bicameral verify example
bin/lab check runs/example.jsonl
python3 scripts/reconstruct.py runs/example.jsonl
```

Senza Krabb, sostituire `krabb bicameral` con `plugin/bin/krabb-plugin-bicameral`. La versione 0.3 richiede il nuovo plugin e il supervisore ricompilato. I registri precedenti rimangono verificabili. Un solo supervisore per utente, un run alla volta. Ogni ID è utilizzabile una sola volta nella stessa directory. Per isolare i gruppi usare `-bridge=false -gamma=0`. Per disattivare i meta-pesi usare `-alpha=0`. Per bloccare i pesi sociali usare `-rate=0`. I tre coefficienti sono in [0,1].

## Prova ibrida e collaudo

Ollama deve servire il GGUF locale gemma4:latest su 127.0.0.1:11434. Il supervisore controlla il catalogo locale e registra il digest. Per ripetere la prova confrontare il digest con evidence/live.json. Nessuna installazione automatica di modelli.

```sh
krabb bicameral run hybrid -calls=6 -tokens=3078 -seconds=90
# A run concluso
krabb bicameral verify hybrid
python3 scripts/live.py --model > report.json
python3 scripts/view.py report.json > legami.html
```

Senza Ollama omettere --model. Per fermare un run usare `krabb bicameral stop ID`. Per l'arresto globale creare ../control/STOP anche a Krabb spento. Il supervisore si chiude con Ctrl-C e arresta il lavoro in corso. Terminato il supervisore, con Ollama disponibile, eseguire `python3 scripts/emergency.py` dal secondo terminale. Lo script crea un proprio STOP temporaneo e prova anche il timeout. Il test di timeout presuppone che 16 inferenze e il caricamento del worker durino più di un secondo.

## Confini e dati

- plugin/ gestisce il protocollo Krabb 0.3 e inoltra comandi via socket Unix, in una directory 0700 dell'utente. Il processo lab è indipendente. I processi dello stesso utente sono fidati. Dopo una terminazione forzata può restare un socket da rimuovere manualmente, solo dopo aver verificato che il supervisore sia spento.
- lab/ avvia un sottoprocesso con ambiente vuoto. Il modulo WASI compilato da worker/ ed engine/ ha memoria massima di 128 MiB, nessun filesystem montato, socket o credenziali. Golang e wazero nel processo ospite sono fidati. I 12 agenti condividono il modulo. La visibilità dei vicini è applicata dal codice, senza isolamento di sicurezza individuale.
- Il supervisore limita ogni run a 1–240 interazioni, 1–120 secondi e 0–16 chiamate. Autorizza il passo successivo dopo ogni evento. Riserva 512 token di contesto più 1 di output per chiamata senza riutilizzare il residuo. Registra separatamente i token dichiarati dal server. Un arresto interrompe il worker e la richiesta HTTP. La cessazione effettiva del calcolo nel server Ollama esterno non è garantita.
- Il journal JSONL contiene configurazione, hash del worker, richieste e risposte ricevute, eventi, grafo finale se disponibile e stato conclusivo. I campi Parents collegano gli eventi precedenti dei due partecipanti. Prev e Hash concatenano tutti i record del supervisore con SHA-256. I log chiusi sono di sola lettura. Conservare Head fuori macchina per rilevare una riscrittura integrale. Un crash può lasciare un log incompleto che check rifiuta. La memoria dello sciame è separata dal journal e si azzera a ogni run.

## Confronto sui meta-pesi

Per aggiungerlo all’esploratore, dopo la suite crea il controllo seguente in una directory di lavoro in cui l’ID alpha-control sia libero.

```sh
krabb bicameral run alpha-control -alpha=0 -seed=42
# Attendere lo stato completed
krabb bicameral verify alpha-control > control.json
python3 scripts/view.py report.json control.json > replay.html
```
