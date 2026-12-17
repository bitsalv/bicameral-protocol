# Repliche firmate in Krabb

Il nodo di replica usa `krabb bicameral mesh`. Il percorso firma eventi locali con Ed25519, verifica quelli ricevuti e ricalcola lo stato a partire dal manifest e dagli eventi ammessi. Due repliche possono avanzare indipendentemente e importare a batch gli eventi dell'altra.

[Diagrammi dell'architettura](architecture.md) · [Specifica del replay](protocol-v0.1.md)

## Collaudo con due repliche

```sh
make test
python3 scripts/mesh_live.py
```

Lo script installa il plugin in una home Krabb temporanea, genera quattro chiavi e avvia due nodi con directory e socket separati. Usa il binario `bicameral-peer` e lascia spento il laboratorio. Usa la stessa macchina e lo stesso orologio. I batch passano esplicitamente tramite la CLI. Lo script non dipende da Ollama. Prima dello scambio, i due registri differiscono. Dopo lo scambio, verifica che coincidano, che i duplicati non contino due volte e che una voce storica non cambi quando un nuovo evento diventa disponibile. Spegne la prima replica, verifica che la seconda firmi durante l'assenza, quindi riavvia la prima e sincronizza gli eventi. Ciascuna replica possiede solo le chiavi degli agenti per cui può firmare.

## Comandi

| Comando | Operazione |
|---|---|
| `bin/bicameral-peer keygen FILE` | Genera un seed privato in un file nuovo con permessi 0600. Scrive su stdout solo la chiave pubblica |
| `mesh init NAME MANIFEST_JSON` | Inizializza una replica con un manifest concordato |
| `mesh view NAME AGENT` | Legge il battito, la testa della catena dell'agente, il cut e la voce |
| `mesh emit NAME INTENT_JSON` | Firma una decisione o un segnale diretto con una chiave locale |
| `mesh share NAME AGENTS_JSON [HAVE_JSON]` | Seleziona un batch rilevante per gli agenti richiesti e include le sue dipendenze |
| `mesh ids NAME` | Elenca gli ID degli eventi ammessi |
| `mesh event NAME ID` | Esporta un singolo evento firmato |
| `mesh apply NAME EVENTS_JSON` | Importa un batch da uno a 64 eventi, con verifica atomica. I prerequisiti possono già essere presenti o essere contenuti nello stesso batch |
| `mesh inbox NAME AGENT` | Elenca gli ID degli eventi destinati all'agente |
| `mesh state NAME` | Esporta la vista diagnostica del replay |

I comandi della tabella usano il prefisso `krabb bicameral`, eccetto la generazione della chiave. Il nodo di replica legge il file `mesh-keys/NAME/AGENT.seed` per firmare. Il file deve avere permessi 0600. Le repliche condividono il manifest con le chiavi pubbliche. Il controllo della chiave avviene sulla replica. L'accesso alla CLI resta riservato ai client fidati dello stesso utente locale.

L'intento contiene `Actor`, `Kind`, `Beat`, `Prev`, `To`, `Label`, `Learned` e `Cut`. Per `decision` copia `Beat`, `Prev` e `Cut` dalla vista letta dall'agente. Per `signal` usa il `Prev` corrente, indica un destinatario e lascia il cut vuoto. Un'intenzione con testa superata viene respinta. Dopo un'interruzione del client, rileggi la testa prima di ripresentare una scelta. La replica ricevente può importare eventi tardivi e rinvia quelli che dichiarano un battito ancora futuro.

Il selettore `krabb bicameral mesh at INSTANCE OP ...` consente di indirizzare un nodo locale avviato con `BICAMERAL_INSTANCE=INSTANCE bin/bicameral-peer serve`. Avvia ogni nodo dalla propria directory dati. Senza selettore, `mesh` usa il socket predefinito del nodo, indipendente da quello del laboratorio. Un file `PEER_STOP` nella directory dati blocca le modifiche a quella replica. Le altre possono continuare a operare.

Il registro firmato usa il punteggio di conformità della specifica v0.1. Meta-pesi, dissonanza e pulsazione collettiva della versione locale restano nella modalità `mind`. Il trasporto di rete, le politiche di ammissione con clock disallineati e gli strumenti nativi per agenti Krabb restano da integrare.

[Esito del collaudo con Krabb 0.1.1](../evidence/mesh-peer-live.json). La prova ha ricostruito cinque eventi e ha verificato che ciascuna replica conserva la voce iniziale anche dopo la riconciliazione. Entrambi i simboli pubblicati sono invece visibili nella voce del battito successivo.

Nel collaudo della versione 0.9, la seconda replica ha firmato una decisione con il primo processo spento. Dopo il riavvio, la prima replica ha ricevuto l'evento e le due viste sono tornate uguali. Il file di pausa di una replica ha bloccato l'importazione locale. Il laboratorio non ha partecipato al collaudo.

## Scambio selettivo

`mesh share team '["carla","dario"]'` seleziona gli eventi propri degli agenti indicati, i messaggi a loro diretti e le emissioni pubbliche dei loro vicini. Include anche i predecessori firmati, gli eventi da cui sono stati appresi i simboli e le tracce citate nei cut. Il batch ha un ordine che permette di applicare le dipendenze prima degli eventi che le usano. Il registro conserva l'ordine per agente tramite la catena firmata. Non esiste un ordine di commit globale.

Il parametro facoltativo `HAVE_JSON` contiene gli ID già ammessi dalla replica ricevente. Dopo ogni batch, il ricevente aggiorna l'inventario. Se `Remaining` è maggiore di zero, può richiedere il prossimo batch con il nuovo inventario. Il comando restituisce al massimo 64 eventi e 64 KiB di eventi serializzati per risposta.

La selezione riduce le copie inutili. Un evento può essere incluso in quanto prova causale, anche se il destinatario originale è un altro agente. L'esempio live mostra proprio un messaggio diretto a Bruno che viene trasferito come prova di un simbolo pubblicato da Anna. Questo sistema non offre riservatezza fra le repliche che ricevono le prove. La sincronizzazione automatica e la selezione autenticata dei destinatari restano da integrare.

```sh
python3 scripts/mesh_selective_live.py
```

[Esito dello scambio selettivo con Krabb](../evidence/mesh-selective-live.json). Le due repliche conservano due storie locali diverse e ricostruiscono la stessa voce per una decisione condivisa.
