# Il protocollo operativo

Bicameral Protocol espone operazioni che un client può chiamare tra un turno e l'altro. Krabb è l'ingresso, il supervisore conserva la psyché e applica le regole del grafo. I client decidono quando e cosa proporre.

## Avvio

Compila con `make test`, avvia `bin/lab serve` dalla radice e installa il plugin 0.7.0 in Krabb come descritto nel README. Poi crea uno sciame con un grafo esplicito.

```sh
krabb bicameral mind create team anna:bruno,bruno:carla
krabb bicameral mind say team anna bruno new:north first
krabb bicameral mind hear team bruno
krabb bicameral mind listen team bruno
krabb bicameral mind reflect team bruno s-1 proposal
krabb bicameral mind say team bruno carla s-1 relay
```

- **Hear** restituisce i messaggi consegnati al singolo agente.
- **Listen** restituisce la voce distinta dai messaggi. Pesa le tracce dei parlanti vicini con decadimento nel tempo logico. La voce può includere una traccia di un vicino indirizzata a un altro agente.
- **Reflect** confronta una proposta già nota all'agente con il simbolo dominante della voce. La dissonanza accumulata apre la fase riflessiva a 0,6 e si ricompone sotto o a 0,3. L'isteresi impedisce che una sola oscillazione intorno a una soglia cambi continuamente fase.
- **Say** conia o inoltra il simbolo. La fase riflessiva dimezza l'autorità corrente della voce. Un simbolo nuovo conserva come meta-peso questa autorità al momento della nascita. Usare o ricevere quel simbolo contribuisce alla sensibilità futura dell'agente.

Il campo `REQUEST` identifica univocamente un'azione per agente nello sciame. Una ripetizione identica restituisce lo stesso evento. Una ripetizione con parametri diversi è respinta. I client possono usare l'ID del turno per deduplicare. Gli stati sono salvati in `minds/` e sopravvivono al riavvio. Lo STOP globale blocca le modifiche e lascia disponibili le letture.

## Integrazione e collaudo

`scripts/mind_live.py` verifica il flusso tramite il binario Krabb, inclusi deduplicazione, isolamento dei gruppi senza archi, cambio di fase e trasmissione del meta-peso. `scripts/mind_model_live.py` mostra un client esterno vincolato a due simboli. Legge voce e inbox da Krabb, consulta Gemma 4 su loopback con un budget di un token di output e inoltra solo una scelta valida.

Il protocollo usa un supervisore locale e una topologia fissa. Il socket è riservato all'utente locale. Gli ID degli agenti sono selezionati dal client operatore e non costituiscono credenziali indipendenti. La CLI supporta agenti esterni governati da un client. L'integrazione nativa come strumenti di agenti Krabb, le identità autenticate e il trasporto tra host restano da sviluppare. La prova della transizione di fase esercita la regola con proposte esplicite. La pulsazione spontanea è una domanda di ricerca distinta.

I comandi `krabb bicameral run/status/verify/stop` conservano il banco di prova numerico e il registro sperimentale.

## Esiti del collaudo

Tramite Krabb 0.1.1 Bruno ha attraversato entrambe le transizioni. Un simbolo coniato nella fase riflessiva ha trasferito un meta-peso di 0,3 e la sensibilità di Carla è passata da 0,6 a 0,45. L'inbox è stata riaperta con lo stesso contenuto dopo il riavvio del supervisore. Nel pilot con Gemma 4, la voce indicava `wet`, il modello ha proposto `dry` in accordo con la sua osservazione e il client ha trasmesso il simbolo scelto a Carla. La dissonanza di Bruno è passata da 0 a 0,3.

[Transizioni e meta-peso](../evidence/mind-live.json) · [Inbox dopo il riavvio](../evidence/mind-restart.json) · [Turno del modello](../evidence/mind-model.json)

## Il battito condiviso

Crea uno sciame con un seed per attivare il battito.

```sh
krabb bicameral mind create team anna:bruno,bruno:carla 42
krabb bicameral mind beat team anna
python3 scripts/clock_live.py
```

Per ogni sciame, il seed produce un periodo fra 3 e 5 secondi, a passi di 500 ms. Per interoperare, rappresenta il seed signed a 64 bit come otto byte big-endian in complemento a due. Leggi i primi otto byte del suo SHA-256 come intero unsigned big-endian, prendi il resto modulo 5 e moltiplica per 500. Somma 3.000 per ottenere il periodo in millisecondi. L'epoca Unix in millisecondi viene fissata alla creazione e conservata nella psyché. Il seed da solo non sincronizza due sciami creati in momenti diversi. I client usano lo stesso descrittore per trovare l'inizio di ogni battito senza un messaggio di via libera.

Per ciascun battito, l'agente legge `hear` e `listen`, applica la propria politica e chiama una delle forme seguenti, sostituendo `BEAT` con il numero aperto da `mind beat`.

```sh
krabb bicameral mind decide team anna BEAT request-1 emit bruno - new:north
krabb bicameral mind decide team bruno BEAT request-2 pass
```

Il campo dopo il destinatario contiene la proposta locale da confrontare con la voce. Usa `-` se non c'è ancora una proposta. Anche `pass` accetta facoltativamente una proposta locale. Una decisione tardiva o aggiuntiva viene respinta. Una ripetizione identica del medesimo ID restituisce la ricevuta originale. Un nodo assente perde il battito e gli altri proseguono. I client possono vedere le emissioni già consegnate durante lo stesso battito. Lo schema è asincrono entro una finestra comune, senza una barriera distribuita.

Il collaudo usa tre client numerici con una politica locale eseguibile senza interazione umana dopo l'avvio. Gli sciami creati senza seed possono usare `turn` e le operazioni manuali di diagnostica della versione 0.4. Lo stato locale e la convalida sono ancora nel supervisore. Portare il battito su più host richiede la distribuzione dello stesso descrittore, orologi allineati e una regola per l'ammissione delle decisioni in presenza di ritardo.

## Misurare la pulsazione collettiva

`krabb bicameral mind pulse team anna` restituisce le transizioni della componente connessa che include Anna. Quando la media della dissonanza raggiunge 0,3 o un agente diventa riflessivo, il gruppo entra in dissonanza. Una maggioranza stretta di agenti riflessivi segna la fase riflessiva. Quando la maggioranza si perde inizia la ricomposizione. Il ciclo si chiude quando nessun agente è riflessivo e la media scende a 0,3 o meno. Questa lettura aggregata non cambia le decisioni locali.

`scripts/pulse_live.py` verifica il passaggio completo mediante una sequenza controllata di proposte e messaggi. `scripts/clock_live.py` verifica che client autonomi possano agire sul ritmo comune. La ricorrenza spontanea del ciclo e la convergenza su una convenzione restano da misurare.

Il collaudo su Krabb 0.1.1 con il seed 42 ha usato un periodo di 4,5 secondi. Tre client hanno completato nove decisioni su tre battiti consecutivi. Un client ha scelto di tacere al secondo battito. I simboli emessi sono scesi da tre a due. Il test ha verificato il rifiuto delle azioni tardive, il limite di una decisione per agente e il divieto di aggirare il battito con `say` diretto. Una prova separata ha attraversato tutte e quattro le fasi collettive, mantenendo isolato un secondo gruppo.

[Registro del battito autonomo](../evidence/clock-live.json) · [Registro delle transizioni collettive](../evidence/pulse-live.json)

## Decidere fra i battiti

Un agente può consegnare subito un simbolo a un vicino usando `signal`. L'operazione non richiede un numero di battito e non consuma la decisione collettiva. Il destinatario vede il simbolo nell'inbox. Entrambi possono riutilizzarlo e incorporano il suo meta-peso. Lo scambio diretto non aggiunge una traccia alla voce degli altri vicini e non fa avanzare il decadimento delle tracce pubblicate.

```sh
krabb bicameral mind signal team anna bruno new:east direct-1
krabb bicameral mind hear team bruno
krabb bicameral mind beat team anna
```

Per promuovere lo stesso simbolo alla voce, usa `mind decide … emit` con l'identificatore restituito da `signal`. Il percorso rispetta il grafo, lo STOP e la deduplicazione per richiesta. La disponibilità asincrona riguarda i messaggi simbolici locali. La politica interna di ciascun agente e il momento in cui la esegue sono una scelta del suo client.

Il collaudo con Krabb 0.1.1 ha verificato che Bruno riceve il simbolo diretto senza renderlo udibile a Carla. Dopo la pubblicazione, lo stesso simbolo entra nella voce ascoltata da Carla. Un successivo messaggio diretto a Bruno lascia invariata la voce di Carla. Il test ha verificato anche deduplicazione e rifiuto di un invio fuori grafo. I tre client autonomi del test sul battito hanno completato di nuovo tutti e nove i turni con la versione 0.7.

[Scambi asincroni e pubblicazione](../evidence/async-live.json) · [Decisioni sul battito con la versione 0.7](../evidence/clock-v07.json)
