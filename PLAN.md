# Bicameral Protocol · Piano di costruzione e risultati · 14 dicembre 2026

## Obiettivo

Verificare se gli scambi lasciano una memoria implicita che modifica le decisioni successive. L'espressione «inconscio collettivo» indica questa ipotesi operativa. I contesti sono dati dall'esperimento. Emergono le associazioni locali tra contesti e simboli, senza significati assegnati ai singoli simboli.

## Prima versione completata

1. **Grafo e apprendimento.** Due gruppi completi di sei agenti, con ponte opzionale 5–6. Ogni agente mantiene conteggi locali per simbolo e contesto. Un contesto privo di associazioni induce l'invenzione di un simbolo. Il simbolo eredita la sensibilità del fondatore alla voce. α miscela la predisposizione individuale e la sensibilità media dei simboli appresi. La voce combina tracce locali pesate e tracce globali con proporzione γ e decadimento su 24 passi. Il peso di oggi si applica anche alle tracce precedenti. La scelta numerica usa una softmax a temperatura 0,08. Il contesto del primo gruppo cambia al passo 121. L'errore di osservazione è dell'8%.
2. **Retroazione sociale.** Il ricevente confronta il simbolo con la propria storia prima di registrare lo scambio. Se a e b contano gli usi nello stesso contesto e nell'altro, il peso verso il parlante si sposta di una frazione rate verso 1 + 0,9(a−b)/(a+b+2). L'arco inverso resta invariato. La regola misura compatibilità locale, senza accesso alle intenzioni altrui. Modifica l'ascolto e lascia invariata la frequenza degli incontri.
3. **Runtime e controlli.** Un plugin CLI Go, un supervisore indipendente e un worker WASI. Log verificabili, stop e budget. La memoria globale è una proiezione delle tracce del run. Con γ > 0 può collegare anche gruppi senza ponte.
4. **Pilota LLM.** Nei primi scambi con almeno due alternative, Gemma sceglie fra i due punteggi maggiori etichettati A e B, alternandone l'ordine. Vede solo i punteggi. La risposta di un token entra nel lessico e modifica le interazioni successive. Il resto del run è numerico. Questo collauda il percorso di inferenza, senza testare comprensione o invenzione linguistica da parte del modello.

## Evidenza locale

Krabb 0.1.1, Go 1.27.4, macOS arm64, wazero 1.12.0, Gemma 4 8B Q4_K_M. Nove test con race detector, go vet e verifica dei moduli superati. Il lettore Python ricostruisce indipendentemente lessici, collegamenti degli eventi e pesi direzionali di 46 grafi completi, inclusa la prima prova manuale. Non è un confronto di equivalenza con il modello A1 di SwarmLab.

| Prova | Risultato |
|---|---|
| 20 coppie, seed 0–19, α=1, γ=0, rate 0 contro 0,4 | 37 scelte diverse su 4.800 confronti, mediana 0 per seed |
| Distribuzione delle differenze | Seed 11, 12, 14 e 15 rispettivamente 1, 33, 1 e 2. Gli altri 16 coincidono |
| Gemma, seed 42 | 6 risposte valide, tutte sul punteggio maggiore. 258 token dichiarati e 3.078 riservati. 3 scelte diverse su 240 rispetto al campionamento numerico |
| Controlli | Replay numerico identico, gruppi isolati senza ponte né memoria globale, limite di un passo rispettato, budget insufficiente e ID duplicato respinti |
| Arresto | Stop per ID, timeout e STOP globale verificati. 53 ms dal segnale globale al log di sola lettura in una prova con richiesta pendente |

La differenza misura divergenza cumulativa delle traiettorie. Non misura utilità, comprensione o criticità. Il confronto precedente di 110 su 240 variava α, mentre il confronto su 20 seed varia rate. Le due misure rispondono a domande diverse.

## Prossime fasi e criteri di passaggio

| Fase | Costruzione | Criterio |
|---|---|---|
| 1 · Utilità dei simboli | Predire il contesto del parlante prima di aggiornare il lessico. Confrontare legami fissi, adattivi e pesi permutati su nuovi seed | Riportare accuratezza bilanciata e intervalli per seed prima e dopo lo shock, anche se l'effetto è nullo |
| 2 · Memoria e ricambio | Serializzare la psyché in uno store distinto dal log, sostituire alcuni agenti e confrontare memoria conservata e azzerata | Misurare recupero delle convenzioni e persistenza delle associazioni senza accesso al journal |
| 3 · Pilota B0 | Dare al modello osservazioni e simboli locali. Confrontare con scelta del massimo, scambi disattivati e più famiglie di modelli | Separare preferenze iniziali e influenza sociale. Misurare costo, qualità e interpretabilità prima di scalare a 30–50 agenti |
| 4 · Distribuzione | Due host Krabb, trasporto autenticato e ordine logico degli scambi. Valutare A2A | Stessa traiettoria numerica del singolo host. Testare duplicati, perdita di connessione e revoca delle autorizzazioni |
| 5 · Ciclo | Aggiungere dissonanza e recupero adattivo dell'obbedienza | Verificare su più dimensioni se le transizioni emergono, confrontando anche run senza shock |

## Verifica della versione 0.3

Il nuovo plugin bicameral riproduce gli eventi di tutti i 45 run completati della suite precedente, incluso il pilota con Gemma. Il registro completo cambia perché include versione, hash del worker e metadati. I file precedenti sono stati conservati. [Suite 0.3](evidence/v03.json) · [Arresti 0.3](evidence/emergency-v03.json)

Un [controllo aggiuntivo](evidence/alpha-control.json) usa seed 42, γ = 0, rate = 0,4 e α = 0. Confrontato con il run reference della suite (α = 1), produce 110 simboli diversi su 240 incontri appaiati. I legami seguono la stessa regola ma i loro valori possono divergere nel corso dell’esperimento. È una verifica preliminare per il paper *Metaweights*.
