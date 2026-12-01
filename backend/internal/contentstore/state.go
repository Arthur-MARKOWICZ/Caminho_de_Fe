package contentstore

import (
	"errors"
	"fmt"
)

// State é o estado editorial de um item (ou de uma versão). Os quatro
// primeiros são os da spec; Superseded só existe para versões antigas.
type State string

const (
	StateNone        State = ""            // item que ainda não existe
	StateDraft       State = "draft"       // rascunho em andamento
	StateInReview    State = "in_review"   // enviado para revisão
	StatePublished   State = "published"   // o que o público vê
	StateUnpublished State = "unpublished" // item sem versão publicada
	StateSuperseded  State = "superseded"  // versão antiga (só histórico)
)

// Action é o que se tenta fazer com um item.
type Action string

const (
	ActionEdit      Action = "edit"      // criar ou editar rascunho, ou restaurar versão
	ActionSubmit    Action = "submit"    // enviar para revisão
	ActionReturn    Action = "return"    // devolver ao rascunho, com nota
	ActionPublish   Action = "publish"   // publicar
	ActionUnpublish Action = "unpublish" // despublicar
)

// ErrInvalidTransition é o erro estável para uma transição fora da tabela.
// Código para a API: InvalidTransitionCode.
var ErrInvalidTransition = errors.New("invalid_transition")

// InvalidTransitionCode é o código estável devolvido pela API.
const InvalidTransitionCode = "invalid_transition"

// InvalidTransitionError diz de qual estado e com qual ação a tentativa veio.
type InvalidTransitionError struct {
	From   State
	Action Action
}

func (e *InvalidTransitionError) Error() string {
	return fmt.Sprintf("%s: não é possível %s a partir de %q", InvalidTransitionCode, e.Action, string(e.From))
}

func (e *InvalidTransitionError) Is(target error) bool { return target == ErrInvalidTransition }

type transitionKey struct {
	from   State
	action Action
}

// transitions é a única fonte das transições válidas. Editar a partir de
// publicado ou despublicado abre um rascunho novo; editar um rascunho o
// substitui; um item em revisão só volta a ser editado depois de devolvido.
var transitions = map[transitionKey]State{
	{StateNone, ActionEdit}:           StateDraft,
	{StateDraft, ActionEdit}:          StateDraft,
	{StatePublished, ActionEdit}:      StateDraft,
	{StateUnpublished, ActionEdit}:    StateDraft,
	{StateDraft, ActionSubmit}:        StateInReview,
	{StateInReview, ActionReturn}:     StateDraft,
	{StateInReview, ActionPublish}:    StatePublished,
	{StatePublished, ActionUnpublish}: StateUnpublished,
}

// Transition devolve o estado seguinte, ou *InvalidTransitionError (que casa
// com ErrInvalidTransition) se a ação não é permitida a partir de from.
func Transition(from State, action Action) (State, error) {
	if to, ok := transitions[transitionKey{from, action}]; ok {
		return to, nil
	}
	return from, &InvalidTransitionError{From: from, Action: action}
}
