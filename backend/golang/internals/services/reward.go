package services

import (
  "fmt"
	"context"

  "github.com/rs/zerolog/log"

	"go_fullstack/internals/enums"
	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"
)

const (
  vrdKey = "view:rewards"
  rType = enums.RewardEntity
)

// Generate user rewards and save them in Redis.
//  - If the rarity is greater than rare, handle it accordingly.
//  - This function is called by the session views package's initializeCarousel function.
// Due to cache validation, it needs to return models.SkinIDs.
//  - This function is used in the session service's ProcessUserSessionData.
// If the return structure for ProcessUserSessionData needs to be different, refactor accordingly.
func GenerateRewards(ctx context.Context,repos infra.Repositories, userID int64, sessionID int64) ([]models.SessionRewards, error){
  log.Info().Msg("GenerateRewards")
  rdCached,err := infra.GetCache[[]*models.Reward](ctx,rdKey)
  if err != nil {
    return nil, fmt.Errorf("failed to get reward cache: %w", err)
 }
  log.Info().Interface("rdCached", rdCached).Msg("GenerateRewards")
  limit := len(rdCached)
  rarities := make([]string, 0,limit)
  rdMap := make(map[string]int64)
  rewards := make([]models.SessionRewards,0,limit)


  for _, cached := range rdCached {
    if(cached.Type == enums.SkinsEntity){
      rarities = append(rarities,cached.Rarity )
      rdMap[cached.Rarity] = cached.ID
    }
	}
  log.Info().Interface("rdMap", rdMap).Msg("GenerateRewards")
  skins,err := repos.Card.FetchSkinsByRarity(limit,rarities)
  log.Info().Interface("skins", skins).Msg("GenerateRewards")
  if err != nil {
	   return nil,err
  }
  err = infra.SetCache(ctx,skins, vrdKey)
  if err != nil {
    return nil, err
  }

  for _ ,skin := range skins {
    rewardID := rdMap[skin.Rarity]
    log.Info().Interface("rewardID", rewardID).Msg("GenerateRewards-Loop")
    reward := models.NewSessionRewardsStruct(rewardID,skin.ID ,enums.SkinsEntity, skin.ImageLink, userID,sessionID)
    rewards = append(rewards, reward)
  }
  log.Info().Interface("rewards", rewards).Msg("GenerateRewards")
 
  return rewards, nil
}
 