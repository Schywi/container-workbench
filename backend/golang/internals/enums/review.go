package enums

// Rarity
const (
	CommonRarity = "Common"
	RareRarity = "Rare"
	EpicRarity = "Epic"
	LegendaryRarity = "Legendary"
	MythicRarity = "Mythic"
)

const (
    CardEntity           = "cards"
    ReviewEntity         = "reviews"
    QuotesEntity         = "quotes"
    SkinsEntity          = "skins"
    MissionEntity        = "missions"
    RewardEntity         = "rewards"
    SessionEntity        = "sessions"
    UserEntity           = "users"
    UserCardsEntity      = "user_cards"
    ContainerAvailability = "container_availability"
    ContainerSessions  = "container_sessions"
)


type Grade = int
const (
    GradeEasy   Grade = 1
	GradeMedium Grade = 2
    GradeHard   Grade = 3
)

type EloValues struct {
    Tiers []string `bun:",array"`
}

type UpdateReviewObject struct {
    Elo       string
    Division  string
    TierIndex int
}

const (
    DivisionStageI    = 3
    DivisionStageII   = 2
    DivisionStageIII  = 1
    DivisionStageIV   = 0
)

const (
    DivisionI    = "I"
    DivisionII   = "II"
    DivisionIII  = "III"
    DivisionIV   = "IV"
)


const (
    EloBronze    = "Bronze"
    EloSilver    = "Silver"
    EloGold      = "Gold"
    EloPlatinum  = "Platinum"
    EloDiamond   = "Diamond"
)

const (
    EloGroupBronze    = 1
    EloGroupSilver    = 2
    EloGroupGold      = 3
    EloGroupPlatinum  = 4
    EloGroupDiamond   = 5
)

