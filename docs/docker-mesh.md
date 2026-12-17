# Due repliche Alpine su rete Docker

Bicameral Protocol 0.11 aggiunge un trasporto di replica facoltativo. Ogni nodo ha il proprio volume dati e firma solo per gli agenti di cui possiede la chiave. Ogni secondo chiede ai peer gli eventi rilevanti che gli mancano. I nodi possono prendere decisioni locali anche quando la connessione cade.

## Avvio rapido

Servono Docker Compose, Python 3 e OpenSSL con supporto Ed25519.

```sh
python3 scripts/docker_mesh.py
```

Lo script compila l'immagine, genera chiavi e certificati temporanei, avvia due container Alpine su una rete interna senza pubblicare porte e crea uno sciame. Separa fisicamente il nodo destro dalla rete Docker. Durante il distacco fa firmare entrambi i nodi. Poi ripristina la rete, verifica il recupero automatico e riavvia una replica con il volume esistente. Rimuove i container e la rete di prova dopo il test. Il test esegue il binario del plugin e i nodi `bicameral-peer` dentro i container. Il demone Krabb e il laboratorio sperimentale non sono necessari in questo collaudo.

Ogni container monta una propria directory dati in `/data` e la configurazione TLS in sola lettura in `/conf`. Le immagini usano un utente senza privilegi e un filesystem di sistema in sola lettura.

## Configurazione per due nodi

Avvia ogni istanza con `bicameral-peer serve --network /conf/network.json`. Senza il flag rimane attivo il solo socket Unix locale. Ogni nodo va inizializzato con lo stesso manifest firmabile, tramite `krabb bicameral mesh init NAME MANIFEST_JSON` se Krabb condivide l'host, oppure tramite il binario del plugin nel container.

```json
{
  "Listen": ":8443",
  "Mesh": "demo",
  "Cert": "/conf/cert.pem",
  "Key": "/conf/key.pem",
  "LocalActors": ["anna", "bruno"],
  "Peers": [{
    "URL": "https://right:8443",
    "Fingerprint": "<sha256-del-certificato-DER>",
    "Actors": ["carla", "dario"]
  }]
}
```

Ogni nodo possiede un certificato TLS distinto. Distribuisci i fingerprint a mano tramite un canale fidato. La chiave privata del certificato resta nel nodo che la usa. Le chiavi TLS identificano le repliche. Le chiavi Ed25519 nel manifest identificano gli agenti e firmano gli eventi. Assegna ogni agente a una sola replica firmataria. Il server TLS accetta solo certificati configurati e validi. Il client verifica il fingerprint esatto del peer e rifiuta i reindirizzamenti.

L'unico endpoint di replica è `POST /v1/share`. Il chiamante invia l'inventario degli ID già ammessi. Il server ricava gli agenti autorizzati dal certificato configurato. La risposta contiene eventi pertinenti più prove causali, in un batch che può essere applicato per intero. Il ricevente verifica firme, dipendenze, conflitti, battito e pertinenza rispetto ai propri agenti prima di aggiornare il registro. Un messaggio diretto può essere incluso come prova di un simbolo pubblicato. Il canale non garantisce riservatezza fra le repliche autorizzate a ricevere quella prova.

## Confini della versione

- Il collaudo attuale usa due container sullo stesso host Docker. Il trasporto è TCP/TLS e la prova disconnette effettivamente una scheda di rete virtuale. L'esecuzione su macchine fisiche con orologi disallineati resta da provare.
- La configurazione è statica. L'aggiunta o revoca di un peer e la rotazione del certificato richiedono un aggiornamento della configurazione e un riavvio.
- Il nodo ritenta le importazioni di eventi futuri. La tolleranza esplicita al disallineamento degli orologi resta da definire.
- Un gruppo di prove causali ancora mancanti deve stare in un batch di 64 eventi e circa 64 KiB. La replica segnala un errore se il gruppo indivisibile eccede il limite. Non ammette frammenti incompleti.
- La demo usa client di prova che prendono decisioni tramite il binario del plugin. Dalla versione 0.12 la demo include anche una prova di trasmissione di un meta-peso firmato. L’integrazione con agenti Krabb autonomi rimane un passo successivo.

[Esito del test di rete](../evidence/docker-mesh-live.json) · [Architettura di replica](architecture.md) · [Specifica firmata](protocol-v0.1.md)
