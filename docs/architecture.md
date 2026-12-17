# Bicameral Protocol · Architettura

Bicameral Protocol è un plugin Go per Krabb. La versione 0.11 distingue il nodo di replica firmato dal laboratorio sperimentale. Ogni agente ha la propria catena firmata. Ogni replica conserva gli eventi che usa, insieme alle dipendenze necessarie per verificarli. Il laboratorio può essere spento e nessuna replica deve autorizzare le decisioni di un'altra.

## 1. Componenti e confini

```mermaid
flowchart LR
    Client["Agenti e client locali<br/>Osservano e scelgono"] -->|comandi| K["Krabb<br/>Plugin Go bicameral"]
    K -->|peer.sock| R["Nodo di replica locale<br/>Firma, convalida e replay"]
    R --> J[("Registro firmato della replica")]
    Key[("Chiavi degli agenti locali")] --> R
    J --> V["Verificatore Go<br/>Replay offline"]
    K -->|lab.sock| S["Laboratorio sperimentale<br/>Budget e STOP"]
    S --> M["mind<br/>Meta-pesi e dissonanza"]
    S --> L["run<br/>Banco di prova numerico"]
    M --> P[("Psyché sperimentale")]
    L --> W["Worker WASI"]
```

Gli agenti mantengono la loro politica. La replica applica localmente le regole del grafo e del battito e firma solo per le chiavi che ospita. Il manifest condiviso fissa la configurazione iniziale. Il seed e l'epoca permettono a ciascun nodo di calcolare il battito col proprio orologio. I nodi condividono eventi verificabili anziché interrogare un arbitro centrale.

## 2. Da messaggio diretto a voce collettiva

```mermaid
sequenceDiagram
    participant A as Anna
    participant R as Registro
    participant B as Bruno
    participant C as Carla

    A->>R: signal east a Bruno, senza attendere il battito
    R-->>B: Simbolo disponibile nell’inbox
    C->>R: Legge la voce del proprio vicinato
    R-->>C: Nessuna traccia pubblica di east

    Note over A,C: Battito n · ogni agente decide se emettere o passare
    A->>R: Decisione firmata: pubblica east a Bruno
    C->>R: Decisione firmata con il cut già letto
    Note over A,C: Dal battito n+1 · east può entrare nel cut di Carla

    C->>R: Chiede la voce per il nuovo battito
    R-->>C: Voce calcolata dalle pubblicazioni precedenti ammesse
```

Anna è vicina sia a Bruno sia a Carla. Il messaggio diretto è disponibile solo nell'inbox di Bruno. Nell'esempio, la pubblicazione rende il simbolo eleggibile per la voce di Carla da un battito successivo. Il *cut* conserva gli ID delle tracce che Carla ha usato. Una pubblicazione ricevuta tardi non modifica quel riferimento.

## 3. Decisioni locali e riallineamento

```mermaid
flowchart TB
    C["Stesso manifest<br/>Seed, epoca, grafo e chiavi pubbliche"]
    C --> A["Replica A<br/>Firma per Anna e Bruno"]
    C --> B["Replica B<br/>Firma per Carla e Dario"]
    A --> L[("Decisioni registrate da A")]
    B --> R[("Decisioni registrate da B")]
    L -->|eventi firmati esportati| X["Scambio selettivo via TLS<br/>Eventi pertinenti e loro dipendenze"]
    R -->|eventi firmati esportati| X
    X --> V["Ogni replica verifica<br/>Firme, dipendenze, duplicati e conflitti"]
    V --> S["Registri locali possono restare diversi<br/>Stessa voce per lo stesso riferimento"]
```

Le due repliche possono decidere prima di scambiarsi gli eventi. Possono tenere registri diversi e verificare comunque la stessa voce storica per una decisione condivisa. La prova passa eventi fuori ordine e duplicati, verifica la persistenza dopo un riavvio e registra una decisione sulla seconda replica mentre la prima è spenta. Il laboratorio resta spento per tutta la prova. Se manca un prerequisito o esiste un conflitto, il batch viene respinto e il registro precedente resta disponibile. Il test selettivo conserva inoltre uno scambio di un vicinato estraneo su ciascun nodo, senza copiarlo nell'altro. Due container Alpine si scambiano ora gli eventi via TLS. La prova su macchine fisiche distinte, la risoluzione dei conflitti e la rotazione delle chiavi restano sviluppi successivi.

[Guida a mesh](mesh.md) · [Docker e TLS](docker-mesh.md) · [Specifica degli eventi firmati](protocol-v0.1.md) · [Protocollo locale](protocol.md)
