# Metaweights

**Nota di ricerca · Bicameral Protocol · 14 dicembre 2026**

## Ipotesi

Uno sciame può trasmettere, insieme ai simboli, i criteri con cui i suoi membri attribuiscono autorità alla voce collettiva. Nel modello, ogni simbolo conserva la sensibilità alla voce di chi lo ha inventato. Ogni agente ricava la propria sensibilità da una combinazione della predisposizione iniziale e della media dei meta-pesi dei simboli usati o ricevuti. Il parametro α regola il peso di questa media.

L'ispirazione bicamerale riguarda il fatto che l'agente contribuisce a una voce che percepisce come esterna. La pulsazione è un'ipotesi ulteriore. Una convenzione potrebbe acquisire autorità, perderla quando le osservazioni la contraddicono e ricomporsi intorno a nuovi simboli. La versione 0.3 implementa lo scambio, con uno shock ambientale al passo 121. L'esperimento sotto non misura una transizione critica né l'alternanza spontanea delle fasi.

## Esperimento numerico

Venti coppie di simulazioni, seed 0–19. Ogni coppia condivide 240 incontri, le osservazioni e i numeri casuali usati per la scelta. Cambia solo α, da 0 a 1. La voce usa le tracce dei vicini (γ = 0), i gruppi sono collegati dal ponte e il tasso di aggiornamento dei legami è 0,4 in entrambi i bracci. I pesi effettivi dei legami possono divergere come conseguenza delle scelte.

Per separare la divergenza delle traiettorie dall'utilità dei simboli, un decodificatore esterno stima il contesto **osservato dal parlante** prima di aggiungere l'evento corrente alla storia. Il riferimento usa l'identità e il contesto osservato dal ricevente. Il secondo decodificatore aggiunge il simbolo alla stima, con quattro pseudo-osservazioni pesate secondo il riferimento. Entrambi apprendono le etichette vere degli incontri precedenti. Il riferimento usa uno smoothing di 0,5 per classe.

La perdita logaritmica è espressa in bit per scambio. Il guadagno del simbolo è la perdita del riferimento meno quella del decodificatore che legge il simbolo. Valori positivi indicano che il simbolo aiuta quest'ultimo. Calcoliamo anche l'accuratezza bilanciata e usiamo il seed come unità del confronto. Le finestre prima e dopo lo shock hanno 120 scambi ciascuna e la storia rimane disponibile attraverso il cambio di contesto. L'analisi è esplorativa.

## Risultati

| Misura | Risultato |
|---|---:|
| Scelte diverse | 1.171 su 4.800 (24,4%) |
| Differenze per seed | Mediana 38 su 240, intervallo osservato 0–220 |
| Effetto di α sul guadagno del simbolo prima dello shock | −0,0007 bit per scambio `[−0,0061; +0,0049]` |
| Effetto di α sul guadagno del simbolo dopo lo shock | +0,0090 bit per scambio `[−0,0029; +0,0232]` |
| Effetto di α sull'accuratezza bilanciata dopo lo shock | +0,06 punti percentuali `[−0,44; +0,64]` |

Gli intervalli sono percentili empirici al 95% da 10.000 ricampionamenti appaiati per seed. Indicano la variabilità di questa misura sul protocollo e sui seed usati. L'effetto sulla scelta dei simboli è eterogeneo. Il vantaggio medio di decodifica con α attivo dopo lo shock è piccolo e l'intervallo attraversa lo zero. Il decodificatore ha accesso supervisionato alle osservazioni passate. La misura riguarda l'informazione utilizzabile da questo decodificatore e non la prestazione autonoma del ricevente.

Il paper dovrà ancora verificare se i meta-pesi aiutino a mantenere una convenzione utile durante più cambi d'ambiente. Un confronto tra meta-pesi ereditati e permutati permetterebbe di distinguere l'effetto specifico dell'eredità dagli effetti di cambiare genericamente la sensibilità alla voce.

## Riproduzione

I dati includono gli identificatori di ogni coppia e le due impronte finali dei registri. Lo script verifica le catene e controlla che gli incontri e le osservazioni coincidano. Per ripetere l'analisi con i registri archiviati, estrarli in `runs/` dalla radice del progetto e usare i comandi seguenti.

```sh
make build
python3 scripts/alpha_study.py --output /tmp/alpha.csv
python3 scripts/alpha_summary.py /tmp/alpha.csv
```

Per rigenerare il braccio α = 0 dai run di riferimento specificati in `evidence/v03.json`, avviare il supervisore e aggiungere `--collect`. La prova numerica non usa Ollama.

- [Risultati per seed](../evidence/metaweights-alpha.csv)
- [Stime aggregate](../evidence/metaweights-alpha-summary.json)
- [README del plugin](../README.md)
