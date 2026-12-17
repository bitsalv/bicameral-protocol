# Meta-pesi nel registro firmato

Bicameral Protocol 0.12 introduce l'estensione sperimentale `meta/0.1` per le decisioni. Ogni agente può dichiarare le prove da cui ha appreso i simboli e una proposta da confrontare con la voce. Le repliche ricostruiscono sensibilità, dissonanza e fase a partire da quei riferimenti. Questo passaggio usa la psyché distribuita e il trasporto TLS già disponibili in `mesh`.

## Formato e replay

Una decisione può contenere `Meta`, con `Inventory` e `Proposal`. L'estensione si firma aggiungendo al corpo canonico l'array `["meta/0.1",Inventory,Proposal]`. Le decisioni precedenti senza l'estensione conservano gli stessi identificatori e firme. Le repliche che devono verificare decisioni estese richiedono un lettore aggiornato.

- `Inventory` contiene fino a 64 identificatori distinti e ordinati di scambi in cui l'agente ha partecipato come mittente o destinatario. Ogni scambio contribuisce con il meta-peso del simbolo, anche quando il simbolo è stato incontrato più volte. `mesh view` propone i 64 scambi più recenti, con precedenza per battito e spareggio per ID.
- `Proposal` cita lo scambio da cui l'agente conosce la propria proposta. Il replay la confronta con il primo simbolo della voce citata. Una proposta richiede una voce non vuota. Una stringa vuota lascia invariata la dissonanza.
- L'estensione usa interi in punti base. L'autorità iniziale è 6.000. La sensibilità è la media intera dei meta-pesi dell'inventario dichiarato. Per una proposta, la dissonanza precedente è moltiplicata per 0,7 con arrotondamento verso il basso. Un disaccordo aggiunge 3.000. A 6.000 l'agente entra nella fase riflessiva e a 3.000 o meno ne esce.
- La fase riflessiva dimezza l'autorità della voce. Quando nasce un simbolo, eredita l'autorità del fondatore dopo l'aggiornamento della sua decisione. Ogni replica può verificare il valore a partire dalle prove firmate.
- Lo scambio selettivo include i riferimenti dell'estensione come dipendenze. Il replay ricostruisce l'inventario dichiarato dall'agente. Il registro non certifica che l'agente abbia dichiarato tutte le sue osservazioni.

Il test di conformità genera in Node le prove firmate e le verifica in Go. La demo Docker esercita la trasmissione durante uno scambio tra registri distinti. La fase locale è parte della regola del protocollo. Le prove non stabiliscono che agenti non istruiti cambino fase spontaneamente o che convergano su una convenzione utile.

[Specifica del registro firmato](protocol-v0.1.md) · [Test Docker](docker-mesh.md) · [Paper Metaweights](https://github.com/bitsalv/metaweights)
