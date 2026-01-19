package domain

import "go.mongodb.org/mongo-driver/bson/primitive"

type RideFareModel struct {
	ID                primitive.ObjectID
	UserID            string
	PackageSlug       string // type of vehicle black., eco, sedan
	TotalPriceInCents float64
}
