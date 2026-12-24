package main

import (
	"context"
	"database/sql"
	"log"

	_ "embed"

	"github.com/joho/godotenv"
	"github.com/zwinslett/hotlog/egress"
	"github.com/zwinslett/hotlog/ingest"
	"github.com/zwinslett/hotlog/listener"
	"github.com/zwinslett/hotlog/notify"
	"github.com/zwinslett/hotlog/pubsub"
	"github.com/zwinslett/hotlog/session"
	"github.com/zwinslett/hotlog/telegram"
)

//go:embed db/schema.sql
var schema string

func main() {
	db, err := sql.Open("sqlite", "hotlog.db")
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()

	// Standup the db from the schema file.
	_, err = db.Exec(schema)
	if err != nil {
		log.Fatal(err)
	}

	// Load the env file for client keys
	err = godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file.")
	}

	// Spin up the NATS server
	ns, nc, err := pubsub.StartEmbedded()
	if err != nil {
		log.Fatal(err)
	}

	defer ns.Shutdown()
	defer nc.Close()

	reader := egress.NewReader(db)
	telegramClient := telegram.NewClient()
	telegramHandler, err := telegram.NewHandler(telegramClient, reader)
	if err != nil {
		log.Fatal(err)
	}

	go telegramHandler.Poll(context.Background())

	telegramDispatcher := notify.NewDispatcher(nc, telegramClient, context.Background(), reader)

	err = telegramDispatcher.SessionStartedMessage()
	if err != nil {
		log.Printf("erorr: %v", err)
	}

	err = telegramDispatcher.LapLoggedMessage()
	if err != nil {
		log.Printf("error: %v", err)
	}

	cache := session.NewCache(nc)
	writer := ingest.NewWriter(db, cache, nc, reader)
	listener.StartListener(20777, cache, writer)
}
