package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Item = factory.New(func(fake *factory.Faker) models.Item {
	return models.Item{
		Name: fake.Word(),
	}
})
