package gql

import (
	"errors"
	"golang_learning/internal/model"
	"log"

	"github.com/graphql-go/graphql"
)

// In-memory storage
var users = []model.User{}

var userType = graphql.NewObject(graphql.ObjectConfig{
	Name: "User",
	Fields: graphql.Fields{
		"username":  &graphql.Field{Type: graphql.String},
		"email":     &graphql.Field{Type: graphql.String},
		"firstName": &graphql.Field{Type: graphql.String},
		"lastName":  &graphql.Field{Type: graphql.String},
		"tracking":  &graphql.Field{Type: graphql.Boolean},
		"active":    &graphql.Field{Type: graphql.Boolean},
	},
})

var rootQuery = graphql.NewObject(graphql.ObjectConfig{
	Name: "RootQuery",
	Fields: graphql.Fields{
		"user": &graphql.Field{
			Type: userType,
			Args: graphql.FieldConfigArgument{
				"username": &graphql.ArgumentConfig{Type: graphql.String},
			},
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				username, ok := p.Args["username"].(string)
				if !ok {
					return nil, nil
				}
				for _, user := range users {
					if user.Username == username {
						return user, nil
					}
				}
				return nil, nil
			},
		},
		"users": &graphql.Field{
			Type: graphql.NewList(userType),
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				return users, nil
			},
		},
	},
})

var rootMutation = graphql.NewObject(graphql.ObjectConfig{
	Name: "RootMutation",
	Fields: graphql.Fields{
		"createUser": &graphql.Field{
			Type: userType,
			Args: graphql.FieldConfigArgument{
				"username":  &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
				"email":     &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
				"firstName": &graphql.ArgumentConfig{Type: graphql.String},
				"lastName":  &graphql.ArgumentConfig{Type: graphql.String},
				"tracking":  &graphql.ArgumentConfig{Type: graphql.Boolean},
				"active":    &graphql.ArgumentConfig{Type: graphql.Boolean},
			},
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				username, _ := p.Args["username"].(string)
				email, _ := p.Args["email"].(string)
				// Basic validation
				if username == "" || email == "" {
					return nil, errors.New("username and email are required")
				}

				// Check for existing user
				for _, user := range users {
					if user.Username == username {
						return nil, errors.New("user already exists")
					}
				}

				firstName, _ := p.Args["firstName"].(string)
				lastName, _ := p.Args["lastName"].(string)
				tracking, _ := p.Args["tracking"].(bool)
				active, _ := p.Args["active"].(bool)

				newUser := model.User{
					Username:  username,
					Email:     email,
					FirstName: firstName,
					LastName:  lastName,
					Tracking:  tracking,
					Active:    active,
				}
				users = append(users, newUser)
				log.Printf("User created: %v", newUser)
				return newUser, nil
			},
		},
		"updateUser": &graphql.Field{
			Type: userType,
			Args: graphql.FieldConfigArgument{
				"username":  &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
				"email":     &graphql.ArgumentConfig{Type: graphql.String},
				"firstName": &graphql.ArgumentConfig{Type: graphql.String},
				"lastName":  &graphql.ArgumentConfig{Type: graphql.String},
				"tracking":  &graphql.ArgumentConfig{Type: graphql.Boolean},
				"active":    &graphql.ArgumentConfig{Type: graphql.Boolean},
			},
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				username, _ := p.Args["username"].(string)

				for i, user := range users {
					if user.Username == username {
						if val, ok := p.Args["email"].(string); ok {
							users[i].Email = val
						}
						if val, ok := p.Args["firstName"].(string); ok {
							users[i].FirstName = val
						}
						if val, ok := p.Args["lastName"].(string); ok {
							users[i].LastName = val
						}
						if val, ok := p.Args["tracking"].(bool); ok {
							users[i].Tracking = val
						}
						if val, ok := p.Args["active"].(bool); ok {
							users[i].Active = val
						}
						log.Printf("User updated: %v", users[i])
						return users[i], nil
					}
				}
				return nil, errors.New("user not found")
			},
		},
	},
})

// Schema
var Schema, _ = graphql.NewSchema(graphql.SchemaConfig{
	Query:    rootQuery,
	Mutation: rootMutation,
})
