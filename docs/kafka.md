# Apache Kafka

An Apache Kafka broker for a project on the **custom** platform, off by default.
One node in KRaft mode — broker and controller in one container, no ZooKeeper —
with an optional web UI. It is a development broker: plaintext, no
authentication, every replication factor set to 1.

Other platforms do not render the service. The setting exists in every project's
configuration, so `service:enable kafka` is accepted there too, but no container
starts.

## Enable

```
madock service:enable kafka
```

The command asks for the Kafka version with the same picker `setup` uses, then
rebuilds the project. To skip the picker:

```
madock service:enable kafka --service-version 4.4.0
```

The menu offers 4.4.0, 4.3.2, 4.2.2 and 3.9.2 (the `apache/kafka` image tags);
"Custom" takes any other tag of that image.

The web UI ([Kafbat UI](https://github.com/kafbat/kafka-ui): topics, messages,
consumer groups) is a second, separate switch:

```
madock service:enable kafka_ui
```

Disable:

```
madock service:disable kafka_ui
madock service:disable kafka
```

Disabling `kafka` takes the UI down with it, whatever its own switch says. The
data volume stays (see [Data](#data)).

## Connect

| From | Bootstrap server |
|---|---|
| The project's containers (php, nodejs, python, golang, ruby, app, workers) | `kafka:9092` |
| The host (an IDE, a CLI client, a test run on the Mac) | `localhost:<port>` |
| The UI in a browser | `http://localhost:<port>` |

The host ports are allocated per project. Read them with:

```
madock info:ports
```

The rows are `kafka` (the broker) and `kafka_ui`.

Use the address from the table, not another name that happens to reach the same
container. A Kafka client connects to the address it was given only once: it
asks the broker for its *advertised* address and reconnects there. The broker
tells clients inside the project `kafka:9092` and clients on the host
`localhost:<port>`. A container given the host port therefore fails: the broker
tells it to reconnect to `localhost`, which inside a container is the container
itself.

When `ports/publish` is `false`, the broker has no host listener and the UI no
host port. Only the project's containers reach Kafka then.

## Topics

A producer that writes to a topic that does not exist creates it, with one
partition. To create topics only yourself — with more partitions, say — turn
that off:

```
madock config:set --name kafka/auto_create_topics --value false
madock rebuild
```

The Kafka command-line tools live in the broker container under
`/opt/kafka/bin`:

```
madock bash --service kafka --shell sh
```

```sh
/opt/kafka/bin/kafka-topics.sh --bootstrap-server kafka:9092 --create --topic orders --partitions 3
/opt/kafka/bin/kafka-topics.sh --bootstrap-server kafka:9092 --list
/opt/kafka/bin/kafka-topics.sh --bootstrap-server kafka:9092 --describe --topic orders

echo '{"id": 1}' | /opt/kafka/bin/kafka-console-producer.sh --bootstrap-server kafka:9092 --topic orders
/opt/kafka/bin/kafka-console-consumer.sh --bootstrap-server kafka:9092 --topic orders --from-beginning

/opt/kafka/bin/kafka-consumer-groups.sh --bootstrap-server kafka:9092 --describe --group my-app
```

Every replication factor is 1: a single broker has no other broker to hold a
second copy, so `--replication-factor` greater than 1 is refused.

## Clients

### PHP

While the service is enabled, the PHP image is built with the `rdkafka`
extension (`php{version}-rdkafka`, librdkafka underneath). `php -m` lists it
after the rebuild. As with memcached, a PHP version for which the package is not
published yet builds without it rather than failing.

Produce:

```php
$conf = new RdKafka\Conf();
$conf->set('bootstrap.servers', 'kafka:9092');

$producer = new RdKafka\Producer($conf);
$topic = $producer->newTopic('orders');
$topic->produce(RD_KAFKA_PARTITION_UA, 0, json_encode(['id' => 1]));
$producer->flush(10000);
```

Consume:

```php
$conf = new RdKafka\Conf();
$conf->set('bootstrap.servers', 'kafka:9092');
$conf->set('group.id', 'my-app');
$conf->set('auto.offset.reset', 'earliest');

$consumer = new RdKafka\KafkaConsumer($conf);
$consumer->subscribe(['orders']);

while (true) {
    $message = $consumer->consume(1000);
    if ($message->err === RD_KAFKA_RESP_ERR_NO_ERROR) {
        // handle $message->payload
    }
}
```

Framework integrations (Laravel, Symfony Messenger transports) build on this
extension; give them `kafka:9092` as the broker.

### Node.js, Python, Go, Ruby

Nothing is installed for these — add a client to the project as any other
dependency and point it at `kafka:9092`:

| Language | Common clients |
|---|---|
| Node.js | `@confluentinc/kafka-javascript`, `kafkajs` |
| Python | `confluent-kafka` (wheels carry librdkafka) |
| Go | `github.com/twmb/franz-go`, `github.com/segmentio/kafka-go` |
| Ruby | `rdkafka`, `karafka` (both build librdkafka at `bundle install`) |

## A consumer as a worker

A consumer is a long-running process; run it as a [worker](workers.md), and set
`restart_policy` to `unless-stopped`, so docker restarts it when it exits (the
default, `no`, leaves it stopped):

```xml
<worker>
    <enabled>true</enabled>
    <user>www-data</user>
    <programs>
        <orders>php bin/consume-orders.php</orders>
    </programs>
</worker>
```

```
madock rebuild
madock logs -s worker-orders
```

A worker starts with the project's main service, not after the broker is ready.
Kafka clients retry the connection on their own, so a consumer that starts a few
seconds early waits rather than fails — do not exit on the first connection
error.

## Configuration

| Key | Default | Meaning |
|---|---|---|
| `kafka/enabled` | `false` | The broker |
| `kafka/repository` | `apache/kafka` | Image |
| `kafka/version` | `4.4.0` | Image tag |
| `kafka/heap` | `512m` | JVM heap, `-Xmx` and `-Xms` both |
| `kafka/auto_create_topics` | `true` | `auto.create.topics.enable` |
| `kafka/ui/enabled` | `false` | The web UI |
| `kafka/ui/repository` | `kafbat/kafka-ui` | UI image |
| `kafka/ui/version` | `v1.5.1` | UI image tag |

```
madock config:set --name kafka/heap --value 1g
madock rebuild
```

## Data

Topics, messages and consumer offsets are kept in the `kafkadata` volume. They
survive `rebuild`, `restart` and `stop`, and `snapshot:create`,
`snapshot:restore` and `project:clone` carry the volume with the rest of the
project ([snapshots](snapshot.md)).

**A version cannot be lowered over existing data.** The log is written in the
format of the version that wrote it, and an older broker refuses to start on a
newer one's: measured with 3.9.2 over a 4.4.0 volume, the broker exits with
`UnsupportedVersionException: Can't read version 4 of BrokerEndpoint`. madock has
no command that empties one volume, so going back means deleting the topics
first, or a new project.

## Limits

- One broker. Nothing that needs a quorum of brokers — replication, `min.insync.replicas` above 1, partition reassignment — can be tried here.
- No authentication or TLS. Anything that can reach the host port can read and write every topic. Keep `ports/publish` off on a machine that others can reach, or use [isolation](isolation.md).
- No Schema Registry and no Kafka Connect.

---

**Back:** [Memcached](memcached.md) · **Next:** [Image packages](image_packages.md)

**Related:** [Workers](workers.md) · [Custom platform](deployment-guide.md#custom-platform) · [Kafka settings](config_reference.md) · [All pages](README.md)
