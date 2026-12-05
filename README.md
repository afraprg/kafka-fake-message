# kafka-fake-message

Kafka fake message generator for testing.

## Run a local Kafka

```bash
docker-compose up -d
```

## Usage

Send 5 random sentences, one every 2 seconds:

```bash
go run . start --brokers 127.0.0.1:9092 --topic example-topic --interval 2 --count 5 --generate
```

Send lines from a file (empty lines are skipped; lines are reused if `--count` exceeds the file length):

```bash
go run . start --brokers 127.0.0.1:9092,127.0.0.1:9093,127.0.0.1:9094 --topic example-topic --interval 2 --count 5 --file example.log
```

### Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--brokers` | `-b` | (required) | Comma-separated list of brokers |
| `--topic` | `-t` | (required) | Topic name |
| `--interval` | `-i` | `10` | Seconds between messages |
| `--count` | `-c` | `10` | Number of messages to send (`0` = unlimited) |
| `--generate` | | `false` | Send random sentences |
| `--file` | | | Send lines from this file |

Exactly one of `--generate` or `--file` must be set. Press Ctrl+C to stop early.
