package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrScenarioDraftAlreadyExists = errors.New("draft already exists")
	ErrScenarioNotEditable        = errors.New("scenario not editable")
)
