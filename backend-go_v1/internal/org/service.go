package org

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"server_v1/db"
)

// Service handles Organisation business logic. It is the only caller of the
// organisation DB queries; handlers must go through Service, never the query
// layer directly.
type Service struct {
	q db.Querier
}

func NewService(q db.Querier) *Service {
	return &Service{q: q}
}

// CreateOrganisation mints an org_<uuid> ID and persists the record. It is
// called by the internal Django→Go sync endpoint on organisation creation.
func (s *Service) CreateOrganisation(ctx context.Context, name string) (db.Organisation, error) {
	id := "org_" + uuid.New().String()
	org, err := s.q.CreateOrganisation(ctx, db.CreateOrganisationParams{
		ID:   id,
		Name: name,
	})
	if err != nil {
		return db.Organisation{}, fmt.Errorf("org.Service.CreateOrganisation: %w", err)
	}
	return org, nil
}
