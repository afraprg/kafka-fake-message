package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/bxcodec/faker/v3"
	"github.com/spf13/cobra"

	"kafka-fake-message/kafka"
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start producing messages",
	Long: `Start producing messages to a topic every --interval seconds until --count
messages are sent (0 = unlimited). Messages are either random sentences
(--generate) or lines from a file (--file); file lines are reused in a loop.`,
	Example: `  kfmg start -b 127.0.0.1:9092 -t example-topic -i 2 -c 5 --generate
  kfmg start -b 127.0.0.1:9092,127.0.0.1:9093 -t example-topic --file example.log`,
	RunE: runStart,
}

func init() {
	rootCmd.AddCommand(startCmd)

	f := startCmd.Flags()
	f.Int64P("count", "c", 10, "number of messages to send (0 = unlimited)")
	f.Int64P("interval", "i", 10, "interval between messages in seconds")
	f.StringP("brokers", "b", "", "comma-separated list of brokers")
	f.StringP("topic", "t", "", "topic name")
	f.String("file", "", "file to read messages from, one per line")
	f.Bool("generate", false, "generate random sentences as messages")
	_ = startCmd.MarkFlagRequired("brokers")
	_ = startCmd.MarkFlagRequired("topic")
}

func runStart(cmd *cobra.Command, _ []string) error {
	f := cmd.Flags()
	brokers, _ := f.GetString("brokers")
	topic, _ := f.GetString("topic")
	interval, _ := f.GetInt64("interval")
	count, _ := f.GetInt64("count")
	generate, _ := f.GetBool("generate")
	file, _ := f.GetString("file")

	if generate == (file != "") {
		return errors.New("exactly one of --generate or --file must be set")
	}
	if interval <= 0 {
		return errors.New("--interval must be greater than 0")
	}
	if count < 0 {
		return errors.New("--count must not be negative")
	}

	next, err := messageSource(generate, file)
	if err != nil {
		return err
	}

	producer, err := kafka.NewProducer(splitBrokers(brokers), topic)
	if err != nil {
		return fmt.Errorf("connect to kafka: %w", err)
	}
	defer producer.Close()

	// Stop cleanly on Ctrl+C.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	for sent := int64(0); count == 0 || sent < count; sent++ {
		if sent > 0 {
			select {
			case <-ctx.Done():
				return nil
			case <-ticker.C:
			}
		}

		msg := next()
		partition, offset, err := producer.Send(msg)
		if err != nil {
			return fmt.Errorf("send message: %w", err)
		}
		fmt.Printf("[%d] partition=%d offset=%d %s\n", sent+1, partition, offset, msg)
	}
	return nil
}

// messageSource returns a function that yields the next message to send.
func messageSource(generate bool, file string) (func() string, error) {
	if generate {
		return faker.Sentence, nil
	}

	content, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	var lines []string
	for _, line := range strings.Split(string(content), "\n") {
		if line = strings.TrimRight(line, "\r"); strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		return nil, fmt.Errorf("file %q has no messages", file)
	}

	i := 0
	return func() string {
		line := lines[i%len(lines)]
		i++
		return line
	}, nil
}

func splitBrokers(s string) []string {
	var brokers []string
	for _, b := range strings.Split(s, ",") {
		if b = strings.TrimSpace(b); b != "" {
			brokers = append(brokers, b)
		}
	}
	return brokers
}
