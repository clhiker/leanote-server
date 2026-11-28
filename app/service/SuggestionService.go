package service

import (
	"github.com/leanote/leanote/app/db"
	"github.com/leanote/leanote/app/info"
	//	. "github.com/leanote/leanote/app/lea"
	"go.mongodb.org/mongo-driver/v2/bson"
	//	"time"
	//	"sort"
)

type SuggestionService struct {
}

// 得到某博客具体信息
func (this *SuggestionService) AddSuggestion(suggestion info.Suggestion) bool {
	if suggestion.Id.IsZero() {
		suggestion.Id = bson.NewObjectID()
	}
	return db.Insert(db.Suggestions, suggestion)
}
