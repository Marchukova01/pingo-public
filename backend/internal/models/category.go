package models

var SubscriptionCategories = []string{
	"Развлечения",
	"Обучение",
	"Связь и облако",
	"Здоровье и спорт",
	"Работа и сервисы",
	"Другое",
}

func ValidSubscriptionCategory(category string) bool {
	for _, allowed := range SubscriptionCategories {
		if category == allowed {
			return true
		}
	}
	return false
}
