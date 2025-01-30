package infra
/*
import (
	"log"
	"testing"

	"github.com/stretchr/testify/assert"
	
)


func TestFetchUserDeckCards(t *testing.T) {
	t.Skip()
	t.Run("should fetch user deck cards successfully", func(t *testing.T) {
		// not work
		limit := 5
		entityIDs := []int64{1}
		subEntityIDs := []int64{1}
		userID := int64(1)
		expected := int(1)

		deck, err := FetchUserDeckCards(limit, entityIDs, userID, subEntityIDs)
		log.Print("TestFetchUserDeckCards", deck)
		assert.NoError(t, err)
		assert.NotNil(t, deck)
		assert.Equal(t, expected, len(deck.UserCards))
		assert.Equal(t,expected, len(deck.EntityIDs))
		assert.Equal(t,expected, len(deck.SubEntityIDs))
	})
}


func TestFetchCardsBasedOnReviews(t *testing.T) {
	t.Skip()
	t.Run("should fetch cards based on reviews successfully", func(t *testing.T) {
		limit := 5
		entityIDs := []int64{1}
		subEntityIDs := []int64{1, 2}
		var expected int = 1

		cards, err := infra.FetchCardsBasedOnReviews(limit, entityIDs, subEntityIDs)
	
		assert.NoError(t, err)
		assert.NotNil(t, cards)
		assert.Equal(t,expected,len(cards))

	})
}

*/