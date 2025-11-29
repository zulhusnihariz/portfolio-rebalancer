package storage

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"portfolio-rebalancer/internal/models"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esutil"
	"github.com/joho/godotenv"
)

const (
	indexName_Portfolio            = "portfolios"
	indexName_RebalanceTransaction = "rebalance_transactions"
)

var (
	esClient *elasticsearch.Client
)

// InitElastic initializes elasticsearch connection with retry logic
func InitElastic() error {
	if _, err := os.Stat(".env"); err == nil {
		// Only load .env if file exists (local dev only)
		if err := godotenv.Load(); err != nil {
			log.Fatalf("Unable to read .env file: %v", err)
		}
	}

	cfg := elasticsearch.Config{
		Addresses: []string{
			os.Getenv("ELASTICSEARCH_URL"),
		},
		Username:  os.Getenv("ELASTICSEARCH_USERNAME"),
		Password:  os.Getenv("ELASTICSEARCH_PASSWORD"),
		Transport: setupTransport(),
	}

	var client *elasticsearch.Client
	var err error

	for i := 1; i <= 5; i++ {
		client, err = elasticsearch.NewClient(cfg)
		if err != nil {
			log.Printf("Failed to create client: %v", err)
		} else {
			_, err = client.Info()
			if err == nil {
				log.Println("Connected to Elasticsearch")
				esClient = client
				return nil
			}
			log.Printf("Client created, but ES not ready: %v", err)
		}

		log.Printf("Retrying connection to Elasticsearch... (%d/5)", i)
		time.Sleep(5 * time.Second)
	}

	return fmt.Errorf("failed to connect to Elasticsearch after retries: %w", err)
}

func SavePortfolio(ctx context.Context, p models.Portfolio) error {
	body, err := json.Marshal(p)
	if err != nil {
		return err
	}

	res, err := esClient.Index(indexName_Portfolio, bytes.NewReader(body), esClient.Index.WithDocumentID(p.UserID))
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("error saving portfolio: %s", res.String())
	}

	log.Printf("Portfolio saved for user %s", p.UserID)
	return nil
}

func GetPortfolio(ctx context.Context, userID string) (*models.Portfolio, error) {
	res, err := esClient.Get("portfolios", userID)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("user not found")
	}

	var esResp struct {
		Source models.Portfolio `json:"_source"`
	}

	if err := json.NewDecoder(res.Body).Decode(&esResp); err != nil {
		return nil, err
	}

	return &esResp.Source, nil
}

func setupTransport() *http.Transport {
	// Load CA cert
	caCert, err := os.ReadFile("./http_ca.crt")
	if err != nil {
		log.Fatalf("Unable to read CA cert: %v", err)
	}

	// Append it to the system pool or new pool
	caCertPool := x509.NewCertPool()
	if ok := caCertPool.AppendCertsFromPEM(caCert); !ok {
		log.Fatalf("Failed to append CA cert to pool")
	}

	// Configure TLS with the CA pool
	tlsConfig := &tls.Config{
		RootCAs: caCertPool,
	}

	// Create custom transport with TLS config
	return &http.Transport{
		TLSClientConfig: tlsConfig,
	}
}

var (
	//flushBytes is flush threshold in bytes
	flushBytes int = 5e+6
)

func SaveRebalanceTransactions(ctx context.Context, rebalanceTransactions []models.RebalanceTransaction) error {
	bi, err := esutil.NewBulkIndexer(esutil.BulkIndexerConfig{
		Index:      indexName_RebalanceTransaction,
		Client:     esClient,
		NumWorkers: 1,
		// if either of these values are met, it will trigger bulk request
		FlushBytes:    int(flushBytes),
		FlushInterval: 10 * time.Second, // The periodic flush interval
	})

	if err != nil {
		return fmt.Errorf("error creating bulk indexer: %v", err)
	}

	for _, transaction := range rebalanceTransactions {
		transaction.InsertedAt = time.Now().Format(time.RFC3339)

		body, err := json.Marshal(transaction)
		if err != nil {
			return fmt.Errorf("failed to marshal rebalance transaction: %v", err)
		}

		indexerItem := esutil.BulkIndexerItem{
			Action: "index",
			Body:   bytes.NewReader(body),
		}

		if err := bi.Add(ctx, indexerItem); err != nil {
			slog.Error("Unable to save rebalance transactions",
				slog.String("user_id", transaction.UserID),
				slog.Any("rebalance_transaction", transaction),
				slog.String("error", err.Error()),
			)
			continue
		}
	}

	if err := bi.Close(ctx); err != nil {
		return fmt.Errorf("error on close bulk indexer: %v", err)
	}

	return nil
}
