package views

import (
	"fmt"

	"github.com/turnerbenjamin/querystack/querymodel"
)

type publicResourceStore struct{}

func NewPublicResourceStore() *publicResourceStore {
	return &publicResourceStore{}
}

func (s *publicResourceStore) GetResource(
	resourceName string,
) (querymodel.Resource, error) {
	switch resourceName {
	default:
		return nil, fmt.Errorf("unable to get resource: invalid resource name '%s'", resourceName)
	}
}
