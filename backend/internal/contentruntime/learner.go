package contentruntime

import "github.com/google/uuid"

// LearnerID identifica a conta dona do progresso. O valor zero significa
// "sem conta" (visitante).
type LearnerID uuid.UUID

// IsZero informa se não há conta.
func (l LearnerID) IsZero() bool { return l == LearnerID{} }

func (l LearnerID) uuid() uuid.UUID { return uuid.UUID(l) }
