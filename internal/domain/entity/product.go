package entity

import "time"

type Product struct {
	ID          string    `json:"id" dynamodbav:"ID"`
	Name        string    `json:"name" dynamodbav:"Name"`
	Code        string    `json:"code" dynamodbav:"Code"`
	Description string    `json:"description" dynamodbav:"Description"`
	CreatedAt   time.Time `json:"createdAt" dynamodbav:"CreatedAt"`
	UpdatedAt   time.Time `json:"updatedAt" dynamodbav:"UpdatedAt"`
}
