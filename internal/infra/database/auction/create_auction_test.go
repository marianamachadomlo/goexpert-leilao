package auction

import (
	"context"
	"fullcycle-auction_go/configuration/database/mongodb"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"os"
	"testing"
	"time"
)

func TestGetAuctionDuration(t *testing.T) {
	t.Setenv("AUCTION_DURATION", "30s")
	t.Setenv("AUCTION_INTERVAL", "")

	duration := GetAuctionDuration()
	if duration != 30*time.Second {
		t.Fatalf("expected duration 30s, got %v", duration)
	}
}

func TestGetAuctionDurationFallbackToInterval(t *testing.T) {
	t.Setenv("AUCTION_DURATION", "")
	t.Setenv("AUCTION_INTERVAL", "15s")

	duration := GetAuctionDuration()
	if duration != 15*time.Second {
		t.Fatalf("expected duration 15s, got %v", duration)
	}
}

func TestGetAuctionDurationDefault(t *testing.T) {
	t.Setenv("AUCTION_DURATION", "")
	t.Setenv("AUCTION_INTERVAL", "")

	duration := GetAuctionDuration()
	if duration != 5*time.Minute {
		t.Fatalf("expected default duration 5m, got %v", duration)
	}
}

func TestAuctionAutoClose(t *testing.T) {
	t.Setenv("AUCTION_DURATION", "2s")

	ctx := context.Background()

	if os.Getenv("MONGODB_URL") == "" {
		t.Setenv("MONGODB_URL", "mongodb://127.0.0.1:27017")
	}
	if os.Getenv("MONGODB_DB") == "" {
		t.Setenv("MONGODB_DB", "auctions")
	}

	database, connErr := mongodb.NewMongoDBConnection(ctx)
	if connErr != nil {
		t.Skipf("MongoDB indisponível, pulando teste de integração: %v", connErr)
	}

	repository := NewAuctionRepository(database)

	auctionEntity, createEntityErr := auction_entity.CreateAuction(
		"Produto Teste",
		"Eletronicos",
		"Descricao do produto para teste automatizado",
		auction_entity.New,
	)
	if createEntityErr != nil {
		t.Fatalf("erro ao criar entidade de leilão: %s", createEntityErr.Error())
	}

	if createErr := repository.CreateAuction(ctx, auctionEntity); createErr != nil {
		t.Fatalf("erro ao persistir leilão: %v", createErr)
	}

	found, findErr := repository.FindAuctionById(ctx, auctionEntity.Id)
	if findErr != nil {
		t.Fatalf("erro ao buscar leilão recém-criado: %v", findErr)
	}
	if found.Status != auction_entity.Active {
		t.Fatalf("status inicial esperado Active, obtido %v", found.Status)
	}

	time.Sleep(3 * time.Second)

	closed, findErr := repository.FindAuctionById(ctx, auctionEntity.Id)
	if findErr != nil {
		t.Fatalf("erro ao buscar leilão após expiração: %v", findErr)
	}
	if closed.Status != auction_entity.Completed {
		t.Fatalf("status esperado Completed após expiração, obtido %v", closed.Status)
	}
}
