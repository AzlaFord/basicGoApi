package api

import (
	"encoding/json"
	"net/http"
)

type CointBalanceParms struct {
	Username string
}

type CointBalanceResponse struct {
	Code    int
	Balance int64
}

type Error struct {
	Code int

	Message string
}
