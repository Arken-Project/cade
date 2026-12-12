package main

import (
	"bytes"
	"cade/models"
	"encoding/json"
	"fmt"
	"os"
)

func loadNodes(path string) ([]models.Instance, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	nodes := []models.Instance{}
	if len(bytes.TrimSpace(data)) == 0 {
		return nodes, nil
	}
	if err := json.Unmarshal(data, &nodes); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return nodes, nil
}
