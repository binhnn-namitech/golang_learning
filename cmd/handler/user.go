package handler

import (
	"golang_learning/internal/gql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/graphql-go/graphql"
)

type RequestBody struct {
	Query         string                 `json:"query"`
	OperationName string                 `json:"operationName"`
	Variables     map[string]interface{} `json:"variables"`
}

func GraphQLHandler(c *gin.Context) {
	var requestBody RequestBody
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	result := graphql.Do(graphql.Params{
		Schema:         gql.Schema,
		RequestString:  requestBody.Query,
		OperationName:  requestBody.OperationName,
		VariableValues: requestBody.Variables,
	})

	if len(result.Errors) > 0 {
		c.JSON(http.StatusBadRequest, result)
		return
	}

	c.JSON(http.StatusOK, result)
}
