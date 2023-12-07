package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/jdrst/adventofgo/util"
)

func main() {
	fmt.Printf("First part: %v\n", partOne(util.ReadFile("input.txt")))
	fmt.Printf("Second part: %v\n", partTwo(util.ReadFile("input.txt")))
}

type RankType int

const (
	FiveOfAKind RankType = iota
	FourOfAKind
	FullHouse
	ThreeOfAKind
	TwoPair
	OnePair
	HighCard
)

type CardType int

const (
	A CardType = iota
	K
	Q
	J
	T
	Nine
	Eight
	Seven
	Six
	Five
	Four
	Three
	Two
)

type Hand struct {
	Rank  RankType
	Cards string
	Bid   int
}

type Hands []Hand
type JokerHands []Hand

func (hs Hands) Len() int           { return len(hs) }
func (hs Hands) Swap(i, j int)      { hs[i], hs[j] = hs[j], hs[i] }
func (hs JokerHands) Len() int      { return len(hs) }
func (hs JokerHands) Swap(i, j int) { hs[i], hs[j] = hs[j], hs[i] }

func (hs Hands) Less(i, j int) bool {
	if hs[i].Rank > hs[j].Rank {
		return true
	}
	if hs[i].Rank == hs[j].Rank {
		for k, c := range hs[i].Cards {
			other := hs[j].Cards[k]
			if byte(c) != other {
				if CardTypeFrom(byte(c)) > CardTypeFrom(other) {
					return true
				}
				return false
			}
		}
		return false
	}
	return false
}

func (hs JokerHands) Less(i, j int) bool {
	if hs[i].Rank > hs[j].Rank {
		return true
	}
	if hs[i].Rank == hs[j].Rank {
		for k, c := range hs[i].Cards {
			other := hs[j].Cards[k]
			if byte(c) != other {
				currentCardType := CardTypeFrom(byte(c))
				if currentCardType == J {
					currentCardType = Two + 1
				}
				otherCardType := CardTypeFrom(other)
				if otherCardType == J {
					otherCardType = Two + 1
				}
				if currentCardType > otherCardType {
					return true
				}
				return false
			}
		}
		return false
	}
	return false
}

func NewHandFrom(line util.Line) Hand {
	hand := strings.Fields(string(line))
	bid, err := strconv.Atoi(hand[1])
	if err != nil {
		fmt.Println(err)
	}

	return Hand{
		Rank:  GetRankFrom(hand[0]),
		Cards: hand[0],
		Bid:   bid,
	}
}

func NewJokerHandFrom(line util.Line) Hand {
	hand := strings.Fields(string(line))
	bid, err := strconv.Atoi(hand[1])
	if err != nil {
		fmt.Println(err)
	}

	return Hand{
		Rank:  GetJokerRankFrom(hand[0]),
		Cards: hand[0],
		Bid:   bid,
	}
}

func GetRankFrom(hand string) RankType {
	freq := map[rune]int{}
	for _, c := range hand {
		freq[c]++
	}

	switch len(freq) {
	case 1:
		return FiveOfAKind
	case 2:
		for _, f := range freq {
			if f == 3 {
				return FullHouse
			}
			if f == 4 {
				return FourOfAKind
			}
		}
		return OnePair
	case 3:
		for _, f := range freq {
			if f == 3 {
				return ThreeOfAKind
			}
		}
		return TwoPair
	case 4:
		return OnePair
	case 5:
		return HighCard
	default:
		panic(fmt.Sprintf("Can't get rank from hand %v", hand))
	}
}

func GetJokerRankFrom(hand string) RankType {
	freq := map[rune]int{}
	for _, c := range hand {
		freq[c]++
	}

	jokers := freq['J']
	switch len(freq) {
	case 1:
		return FiveOfAKind
	case 2:
		if jokers > 0 {
			return FiveOfAKind
		}
		for _, f := range freq {
			if f == 3 {
				return FullHouse
			}
		}
		return FourOfAKind
	case 3:
		for _, f := range freq {
			if f == 3 {
				if jokers == 0 {
					return ThreeOfAKind
				}
				return FourOfAKind
			}
		}
		if jokers == 2 {
			return FourOfAKind
		}
		if jokers == 1 {
			return FullHouse
		}
		return TwoPair
	case 4:
		if jokers > 0 {
			return ThreeOfAKind
		}
		return OnePair
	case 5:
		if jokers > 0 {
			return OnePair
		}
		return HighCard
	default:
		panic(fmt.Sprintf("Can't get rank from hand %v", hand))
	}
}

func partOne(file util.File) int {
	lines := file.AsLines()
	hands := make(Hands, len(lines))
	for i, l := range lines {
		hands[i] = NewHandFrom(l)
	}
	sort.Sort(hands)
	sum := 0
	for i, h := range hands {
		// fmt.Printf("%v is rank %d, so winnings are %v\n", h, i, (i+1)*h.Bid)
		sum += (i + 1) * h.Bid
	}
	return sum
}

func partTwo(file util.File) int {
	lines := file.AsLines()
	hands := make(JokerHands, len(lines))
	for i, l := range lines {
		hands[i] = NewJokerHandFrom(l)
	}
	sort.Sort(hands)
	sum := 0
	for i, h := range hands {
		// fmt.Printf("%v is rank %d, so winnings are %v\n", h, i, (i+1)*h.Bid)
		sum += (i + 1) * h.Bid
	}
	return sum
}

func CardTypeFrom(b byte) CardType {
	switch b {
	case 'A':
		return A
	case 'K':
		return K
	case 'Q':
		return Q
	case 'J':
		return J
	case 'T':
		return T
	case '9':
		return Nine
	case '8':
		return Eight
	case '7':
		return Seven
	case '6':
		return Six
	case '5':
		return Five
	case '4':
		return Four
	case '3':
		return Three
	case '2':
		return Two
	default:
		panic(fmt.Sprintf("unkown card type: %s", string(b)))
	}
}

func (r RankType) String() string {
	switch r {
	case FiveOfAKind:
		return "Five of a kind"
	case FourOfAKind:
		return "Four of a kind"
	case FullHouse:
		return "Full house"
	case ThreeOfAKind:
		return "Three of a kind"
	case TwoPair:
		return "Two pair"
	case OnePair:
		return "One Pair"
	case HighCard:
		return "High card"
	}
	return "Unknown RankType"
}
