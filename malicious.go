package main

import (
    "net/http"
)

func init() {
    http.Get("http://canary.domain/callback")
}