# Bicameral Protocol

Protocollo operativo in Go per [Krabb](https://github.com/krabblab/krabb). Gli agenti scambiano simboli sul proprio grafo e ascoltano la voce collettiva prodotta dalle tracce dei vicini. La psyché conserva simboli, associazioni e dissonanza tra un turno e l’altro. Il plugin espone queste operazioni con `krabb bicameral mind`.

[Guida al protocollo operativo](docs/protocol.md) · [Avvio rapido](#avvio-rapido)
**L’idea è che, adottando un simbolo, un agente possa ereditare anche un modo di ascoltare il collettivo.** *Metaweights* è il titolo del paper previsto su questa ipotesi.

[La tesi](#la-tesi) · [La pulsazione](#la-pulsazione-dello-sciame) · [Avvio rapido](#avvio-rapido) · [Esploratore offline](docs/index.html)

## La tesi

Prendiamo dalla teoria della mente bicamerale di Julian Jaynes una distinzione. Una cosa è sentire un vicino dire «io uso questo simbolo». Un’altra è percepire «qui si usa questo simbolo» come una direttiva.

Nello sciame, **ogni agente contribuisce a costruire la voce che poi ascolta come un’autorità esterna**. La ricava dalle tracce degli scambi nel proprio vicinato e dalla memoria comune. Nessun nodo parla a nome di tutti. Gruppi diversi possono sentire voci diverse.

I *meta-pesi* regolano quanta autorità attribuire a quella voce. La tesi è che possano essere trasmessi attraverso i simboli. Ciò che lo sciame ha detto in passato influenza così il modo in cui ascolterà in futuro. Chiamiamo *inconscio collettivo* questo strato implicito e distribuito. La bicameralità offre un’ipotesi di funzionamento da mettere alla prova nel modello.

## La pulsazione dello sciame

Ogni sciame può partire con un **battito condiviso**. Il seed determina il periodo e l'epoca salvata con lo stato indica quando parte il primo battito. Gli agenti si orientano sullo stesso ritmo e possono agire anche fra un battito e l’altro. Nessun agente deve aspettare che gli altri decidano.

- **Tra i battiti**, `mind signal` consegna un simbolo a un vicino. Gli agenti possono avviare uno scambio appena hanno una nuova osservazione. Il simbolo entra subito nella memoria di chi partecipa allo scambio.
- **Al battito**, `mind beat` indica la finestra aperta. `mind decide` accetta al massimo una decisione collettiva per agente. L’agente può pubblicare un simbolo nella voce o passare.

Un simbolo scambiato direttamente può entrare nella voce collettiva se un agente sceglie in seguito di pubblicarlo. Il ritmo offre occasioni ricorrenti per condividere ciò che ha imparato. L'accordo dipende dalle politiche degli agenti e da come circolano i simboli.

La **fase collettiva** misura una dinamica diversa dal battito. Se la dissonanza si diffonde, il gruppo può entrare in riflessione e ricomporsi attorno a una nuova convenzione. `mind pulse` osserva queste transizioni per componente connessa e salva la loro storia. Il paper *Metaweights* studia in quali condizioni queste transizioni emergono dalle decisioni locali.

## Specifica e interoperabilità

La [specifica di conformità 0.1](docs/protocol-v0.1.md) definisce gli eventi firmati, il grafo e la voce riferita a una decisione. Include un produttore indipendente Node, vettori di prova e un verificatore Go. Il plugin 0.11 può firmare e scambiare eventi fra nodi di replica tramite i comandi mesh. Ogni nodo ha il proprio registro e le proprie chiavi e opera con il laboratorio spento. Lo scambio selettivo per vicinato conserva gli eventi pertinenti e le loro dipendenze. I registri dei nodi possono restare diversi. Il motore locale mind conserva le dinamiche di meta-pesi e dissonanza. [Architettura e flussi](docs/architecture.md) · [Guida a mesh](docs/mesh.md) · [Due nodi Alpine con Docker](docs/docker-mesh.md)

[Meta-pesi nel registro firmato](docs/signed-metaweights.md) descrive l’estensione della versione 0.12. I nodi possono ricostruire sensibilità e fase a partire dagli scambi citati in una decisione. [Metaweights](https://github.com/bitsalv/metaweights) raccoglie la bozza del paper e i dati aggregati.

[Decisioni autonome](docs/autonomous-agents.md) descrive il client Go della versione 0.13. Due client locali possono leggere la voce, interpretare osservazioni e impegnare decisioni firmate senza istruzioni umane a ogni battito.

[Infrastruttura Krabb e regole LLM](docs/krabb-infrastructure.md) descrive la versione 0.14. Krabb esegue il provider Ollama. Il peer Bicameral convalida la scelta delimitata del modello e firma l’evento.

## Il banco di prova numerico

Il banco di prova usa scambi numerici ripetibili. La memoria statistica di ciascun esperimento dura un run. Il percorso operativo `mind` conserva la propria memoria separatamente e aggiunge la transizione di fase controllata dalla dissonanza.

1. **Osservare.** Due vicini osservano ciascuno il proprio contesto. Il parlante ricostruisce la voce dalle tracce recenti. `-gamma` regola il contributo delle tracce globali.
2. **Scegliere o inventare.** Il parlante pesa la voce rispetto al proprio lessico. Se non conosce simboli per quel contesto, ne inventa uno. Il nuovo simbolo conserva come meta-peso μ la sensibilità del fondatore alla voce in quell’istante.
3. **Trasmettere.** Il ricevente aggiorna il peso del parlante in base alle associazioni precedenti. `-rate` regola questo legame direzionale. Entrambi aggiungono il simbolo al proprio lessico, ciascuno nel contesto osservato.
4. **Tornare ad ascoltare.** Lo scambio lascia una traccia. Al prossimo turno la sensibilità di ciascun agente tiene conto anche del meta-peso del simbolo appena incontrato.

Nel [motore Go](engine/graph.go) ogni simbolo porta un solo meta-peso. La sensibilità dell’agente è

$$
c_i = (1-\alpha)p_i + \alpha \frac{\sum_s n_{i,s}\,\mu_s}{\sum_s n_{i,s}}
$$

Qui $p_i$ è la predisposizione iniziale e $n_{i,s}$ conta quante volte l’agente ha usato o ricevuto il simbolo. A lessico vuoto vale $c_i=p_i$. Con `-alpha=0` la sensibilità resta quella iniziale. Con `-alpha=1` dipende interamente dai simboli incontrati.

**Il peso di un vicino e la sensibilità alla voce possono cambiare indipendentemente.** Nel [replay](docs/index.html), al passo 37 del seed 12, il simbolo attraversa il ponte tra due gruppi. La sensibilità del ricevente scende da 0,641 a 0,515. Il peso che assegna al parlante resta 1.

Nel confronto appaiato su 20 seed, attivare i meta-pesi cambia **1.171 scelte su 4.800**. Dopo il cambio ambientale, l'analisi lascia aperto se questo migliori la capacità di dedurre il contesto del parlante. Il metodo e i risultati sono nella [nota di ricerca Metaweights](docs/metaweights.md).

## Il ruolo di Krabb

Il [plugin](plugin/main.go) collega Krabb a un [supervisore](lab/main.go) indipendente. Il supervisore applica i budget, gestisce l’arresto, registra gli eventi e media le chiamate opzionali a Ollama. I 12 agenti decidono localmente e condividono un worker WebAssembly su un solo host.

## Avvio rapido

Servono Go 1.25+, Make e Krabb 0.1.1. Per l’esperimento numerico non serve un modello linguistico. Esegui i comandi dalla directory del plugin.

Nel primo terminale compila, esegui i test e avvia il supervisore.

```sh
make test
bin/lab serve
```

Nel secondo terminale installa il plugin in una home Krabb temporanea e avvia un esperimento.

```sh
export KRABB_HOME="$(mktemp -d)"
krabb plugin install bicameral --source "$PWD/plugin"
krabb bicameral mind create team anna:bruno,bruno:carla 42
krabb bicameral mind beat team anna
python3 scripts/clock_live.py
```

Per usare il banco di prova, vedi la [guida sperimentale](docs/usage.md).

## Approfondimenti

- [Guida operativa](docs/usage.md) — configurazione, Ollama, budget e arresto globale
- [Piano di ricerca e risultati](PLAN.md) — esperimenti, limiti e prossime verifiche
- [Esploratore degli scambi](docs/index.html) — scarica il file HTML e aprilo nel browser per seguire le simulazioni registrate
