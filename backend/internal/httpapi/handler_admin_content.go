package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"

	"caminho-de-fe/backend/internal/audit"
	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/contentstore"

	"github.com/go-chi/chi/v5"
)

// contentAdmin é a API admin de conteúdo (/admin/content/*). Toda escrita roda
// numa transação de autoria junto com o registro de auditoria; publicar e
// despublicar pedem a recarga do runtime depois do commit.
type contentAdmin struct {
	store  *contentstore.Store
	reload func(context.Context) error
}

// adminContentRoutes monta as rotas de conteúdo. Publicar e despublicar passam
// por requireSession: só a sessão humana pode torná-los efetivos.
func adminContentRoutes(r chi.Router, sqlDB *sql.DB, reload func(context.Context) error) {
	c := contentAdmin{store: contentstore.New(sqlDB), reload: reload}
	r.Get("/content/items", c.listItems)
	r.Get("/content/item", c.getItem)
	r.Put("/content/item", c.saveDraft)
	r.Post("/content/item/submit", c.submit)
	r.Post("/content/item/return", c.returnItem)
	r.Get("/content/item/history", c.history)
	r.Get("/content/item/version", c.version)
	r.Get("/content/item/compare", c.compare)
	r.Post("/content/item/restore", c.restore)
	r.With(requireSession).Post("/content/item/publish", c.publish)
	r.With(requireSession).Post("/content/item/unpublish", c.unpublish)
}

// requireSession recusa com 403 qualquer canal que não seja a sessão humana
// (por exemplo, tokens de agente no futuro). Roda depois de withActor.
func requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor, ok := audit.ActorFrom(r.Context())
		if !ok || actor.Channel != audit.ChannelSession {
			writeJSON(w, http.StatusForbidden, ContentError{
				Error:   "forbidden",
				Message: ptr("Publicar e despublicar exigem uma sessão de administrador; outros canais só editam rascunhos."),
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func ptr[T any](v T) *T { return &v }

// validationError leva os problemas de validação que recusam a ação; devolvê-lo
// de dentro da transação a desfaz.
type validationError struct{ issues []contentruntime.Issue }

func (e *validationError) Error() string {
	return fmt.Sprintf("validation_failed: %d problema(s)", len(e.issues))
}

func contentPath(w http.ResponseWriter, r *http.Request) (string, bool) {
	p := r.URL.Query().Get("path")
	if !contentstore.IsPackagePath(p) {
		writeContentError(w, contentstore.ErrInvalidPath)
		return "", false
	}
	return p, true
}

func decodeContentBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxContentBody)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		if isBodyTooLarge(err) {
			writeJSON(w, http.StatusRequestEntityTooLarge, ContentError{
				Error:   bodyTooLarge,
				Message: ptr("O corpo ultrapassa o limite de 1 MiB."),
			})
			return false
		}
		writeJSON(w, http.StatusBadRequest, ContentError{Error: "invalid_body", Message: ptr("O corpo precisa ser um JSON válido, com os campos descritos no contrato, de até 1 MiB.")})
		return false
	}
	return true
}

func writeContentError(w http.ResponseWriter, err error) {
	var (
		val  *validationError
		conf *contentstore.ConflictError
		tr   *contentstore.InvalidTransitionError
	)
	switch {
	case errors.As(err, &val):
		writeJSON(w, http.StatusUnprocessableEntity, ContentError{
			Error:   "validation_failed",
			Message: ptr("O conteúdo não passou na validação; corrija os problemas em issues e tente de novo. Nada foi gravado."),
			Issues:  ptr(toAPIIssues(val.issues)),
		})
	case errors.As(err, &conf):
		writeJSON(w, http.StatusConflict, ContentError{
			Error:            "conflict",
			Message:          ptr(fmt.Sprintf("Outra pessoa salvou este item depois da versão %d; a mais recente é a %d. Recarregue o item antes de editar.", conf.Base, conf.Current)),
			BaseVersionId:    ptr(conf.Base),
			CurrentVersionId: ptr(conf.Current),
		})
	case errors.As(err, &tr):
		writeJSON(w, http.StatusConflict, ContentError{
			Error:   contentstore.InvalidTransitionCode,
			Message: ptr(tr.Error()),
			State:   ptr(string(tr.From)),
			Action:  ptr(string(tr.Action)),
		})
	case errors.Is(err, contentstore.ErrNotFound):
		writeJSON(w, http.StatusNotFound, ContentError{Error: "content_not_found", Message: ptr("O item ou a versão não existe.")})
	case errors.Is(err, contentstore.ErrInvalidPath):
		writeJSON(w, http.StatusBadRequest, ContentError{Error: "invalid_path", Message: ptr("O caminho precisa ser o de um documento do pacote de conteúdo, como lessons/a-biblia.md, quizzes/a-biblia.yaml ou catalog.yaml.")})
	case errors.Is(err, contentstore.ErrNoteRequired):
		writeJSON(w, http.StatusBadRequest, ContentError{Error: "note_required", Message: ptr("Devolver exige uma nota explicando o motivo.")})
	default:
		log.Printf("content admin: %v", err)
		writeJSON(w, http.StatusInternalServerError, ContentError{Error: "internal_error"})
	}
}

func toAPIIssues(in []contentruntime.Issue) []ContentIssue {
	out := make([]ContentIssue, 0, len(in))
	for _, i := range in {
		out = append(out, ContentIssue{Path: optionalString(i.Path), Field: optionalString(i.Field), Code: i.Code, Message: i.Message})
	}
	return out
}

func toAPIVersion(v contentstore.Version, withBody bool) ContentVersion {
	out := ContentVersion{
		Id: v.ID, Path: v.Path, State: ContentVersionState(v.State), Origin: v.Origin,
		Channel: optionalString(v.Channel), BaseVersionId: v.BaseVersionID, Note: optionalString(v.Note), CreatedAt: v.CreatedAt,
	}
	if v.AuthorID != nil {
		out.AuthorId = ptr(v.AuthorID.String())
	}
	if withBody {
		out.Body = ptr(v.Body)
	}
	return out
}

// bodyIssues são os avisos de um texto: formato do documento e pendências
// editoriais de publicação.
func bodyIssues(path, body string) []contentruntime.Issue {
	issues := contentruntime.ValidateDocument(path, []byte(body))
	return append(issues, contentruntime.PublishCriteria(path, []byte(body))...)
}

// write roda op numa transação de autoria, grava a auditoria que op devolve na
// mesma transação e confirma. Se reloads, pede a recarga do runtime depois do
// commit; a falha dela não desfaz nada e vira aviso em warnings.
func (c contentAdmin) write(w http.ResponseWriter, r *http.Request, reloads bool,
	op func(ctx context.Context, tx *contentstore.Tx, actor audit.Actor) (any, audit.Entry, error)) {
	actor, ok := audit.ActorFrom(r.Context())
	if !ok {
		writeContentError(w, audit.ErrNoActor)
		return
	}
	var resp any
	err := c.store.WithTx(r.Context(), func(tx *contentstore.Tx) error {
		out, entry, err := op(r.Context(), tx, actor)
		if err != nil {
			return err
		}
		resp = out
		return audit.Record(r.Context(), tx.SQL(), entry)
	})
	if err != nil {
		writeContentError(w, err)
		return
	}
	if reloads {
		if err := c.reload(context.WithoutCancel(r.Context())); err != nil {
			log.Printf("content admin: recarga depois da publicação falhou (a mudança está salva): %v", err)
			resp.(warnable).addWarning(ContentWarning{
				Code:    "reload_failed",
				Message: "A mudança foi salva, mas o servidor não conseguiu recarregar o conteúdo agora; ela aparecerá no próximo SIGHUP ou reinício.",
			})
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

type warnable interface{ addWarning(ContentWarning) }

func (p *PublishResult) addWarning(w ContentWarning)   { p.Warnings = append(p.Warnings, w) }
func (u *UnpublishResult) addWarning(w ContentWarning) { u.Warnings = append(u.Warnings, w) }

func contentEntry(action, path, summary string) audit.Entry {
	return audit.Entry{Action: action, TargetType: "content", TargetID: path, Summary: summary}
}

func (c contentAdmin) saveDraft(w http.ResponseWriter, r *http.Request) {
	path, ok := contentPath(w, r)
	if !ok {
		return
	}
	var req SaveContentRequest
	if !decodeContentBody(w, r, &req) {
		return
	}
	c.write(w, r, false, func(ctx context.Context, tx *contentstore.Tx, actor audit.Actor) (any, audit.Entry, error) {
		v, err := tx.SaveDraft(ctx, actor, path, req.Body, req.BaseVersionId)
		if err != nil {
			return nil, audit.Entry{}, err
		}
		return SaveContentResult{Version: toAPIVersion(v, true), Issues: toAPIIssues(bodyIssues(path, v.Body))},
			contentEntry("content.save_draft", path, fmt.Sprintf("Rascunho salvo (versão %d)", v.ID)), nil
	})
}

func (c contentAdmin) restore(w http.ResponseWriter, r *http.Request) {
	path, ok := contentPath(w, r)
	if !ok {
		return
	}
	var req RestoreContentRequest
	if !decodeContentBody(w, r, &req) {
		return
	}
	c.write(w, r, false, func(ctx context.Context, tx *contentstore.Tx, actor audit.Actor) (any, audit.Entry, error) {
		v, err := tx.Restore(ctx, actor, path, req.VersionId, req.BaseVersionId)
		if err != nil {
			return nil, audit.Entry{}, err
		}
		return SaveContentResult{Version: toAPIVersion(v, true), Issues: toAPIIssues(bodyIssues(path, v.Body))},
			contentEntry("content.restore", path, fmt.Sprintf("Versão %d restaurada como rascunho %d", req.VersionId, v.ID)), nil
	})
}

func (c contentAdmin) submit(w http.ResponseWriter, r *http.Request) {
	path, ok := contentPath(w, r)
	if !ok {
		return
	}
	c.write(w, r, false, func(ctx context.Context, tx *contentstore.Tx, _ audit.Actor) (any, audit.Entry, error) {
		v, err := tx.Submit(ctx, path)
		if err != nil {
			return nil, audit.Entry{}, err
		}
		if issues := contentruntime.ValidateDocument(path, []byte(v.Body)); len(issues) > 0 {
			return nil, audit.Entry{}, &validationError{issues}
		}
		return toAPIVersion(v, true), contentEntry("content.submit", path, fmt.Sprintf("Versão %d enviada para revisão", v.ID)), nil
	})
}

func (c contentAdmin) returnItem(w http.ResponseWriter, r *http.Request) {
	path, ok := contentPath(w, r)
	if !ok {
		return
	}
	var req ReturnContentRequest
	if !decodeContentBody(w, r, &req) {
		return
	}
	c.write(w, r, false, func(ctx context.Context, tx *contentstore.Tx, _ audit.Actor) (any, audit.Entry, error) {
		v, err := tx.Return(ctx, path, req.Note)
		if err != nil {
			return nil, audit.Entry{}, err
		}
		return toAPIVersion(v, true), contentEntry("content.return", path, fmt.Sprintf("Versão %d devolvida ao rascunho", v.ID)), nil
	})
}

// publish aplica a transição e valida o pacote como ficaria com ela, tudo na
// transação: se a validação falhar, o erro desfaz a transição e o público segue
// como estava. A recarga do runtime vem só depois do commit.
func (c contentAdmin) publish(w http.ResponseWriter, r *http.Request) {
	path, ok := contentPath(w, r)
	if !ok {
		return
	}
	c.write(w, r, true, func(ctx context.Context, tx *contentstore.Tx, _ audit.Actor) (any, audit.Entry, error) {
		v, err := tx.Publish(ctx, path)
		if err != nil {
			return nil, audit.Entry{}, err
		}
		candidate, err := tx.PublishedFS(ctx)
		if err != nil {
			return nil, audit.Entry{}, err
		}
		if issues := contentruntime.ValidatePublish(candidate, path); len(issues) > 0 {
			return nil, audit.Entry{}, &validationError{issues}
		}
		return &PublishResult{Version: toAPIVersion(v, false), Warnings: []ContentWarning{}},
			contentEntry("content.publish", path, fmt.Sprintf("Versão %d publicada", v.ID)), nil
	})
}

func (c contentAdmin) unpublish(w http.ResponseWriter, r *http.Request) {
	path, ok := contentPath(w, r)
	if !ok {
		return
	}
	c.write(w, r, true, func(ctx context.Context, tx *contentstore.Tx, _ audit.Actor) (any, audit.Entry, error) {
		if err := tx.Unpublish(ctx, path); err != nil {
			return nil, audit.Entry{}, err
		}
		candidate, err := tx.PublishedFS(ctx)
		if err != nil {
			return nil, audit.Entry{}, err
		}
		if issues := contentruntime.ValidatePackage(candidate); len(issues) > 0 {
			return nil, audit.Entry{}, &validationError{issues}
		}
		return &UnpublishResult{Path: path, State: ContentStateUnpublished, Warnings: []ContentWarning{}},
			contentEntry("content.unpublish", path, "Item despublicado"), nil
	})
}

func (c contentAdmin) listItems(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	state, typ := q.Get("state"), q.Get("type")
	if state != "" && !validContentState(state) || typ != "" && !validContentType(typ) {
		writeJSON(w, http.StatusBadRequest, ContentError{Error: "invalid_query", Message: ptr("state deve ser draft, in_review, published ou unpublished; type deve ser catalog, lesson, quiz, glossary, timeline, library, library_categories, prayer, saint, devotion, virtue ou sin.")})
		return
	}
	items, err := c.store.ListItems(r.Context())
	if err != nil {
		writeContentError(w, err)
		return
	}
	out := ContentItemList{Items: make([]ContentItemSummary, 0, len(items))}
	for _, it := range items {
		t := contentstore.ItemType(it.Path)
		if state != "" && string(it.State) != state || typ != "" && t != typ {
			continue
		}
		s := ContentItemSummary{
			Path: it.Path, Type: ContentItemType(t), State: ContentState(it.State),
			PublishedVersionId: it.PublishedVersionID, OpenVersionId: it.OpenVersionID,
			Channel: optionalString(it.Channel), UpdatedAt: it.UpdatedAt,
		}
		if it.AuthorID != nil {
			s.AuthorId = ptr(it.AuthorID.String())
		}
		out.Items = append(out.Items, s)
	}
	if state == string(contentstore.StateInReview) {
		sort.SliceStable(out.Items, func(i, j int) bool { return out.Items[i].UpdatedAt.Before(out.Items[j].UpdatedAt) })
	}
	writeJSON(w, http.StatusOK, out)
}

func validContentState(s string) bool {
	switch ContentState(s) {
	case ContentStateDraft, ContentStateInReview, ContentStatePublished, ContentStateUnpublished:
		return true
	}
	return false
}

func validContentType(s string) bool {
	switch s {
	case contentstore.TypeCatalog, contentstore.TypeLesson, contentstore.TypeQuiz, contentstore.TypeGlossary,
		contentstore.TypeTimeline, contentstore.TypeLibrary, contentstore.TypeLibraryCategories, contentstore.TypePrayer, contentstore.TypeSaint, contentstore.TypeDevotion,
		contentstore.TypeVirtue, contentstore.TypeSin:
		return true
	}
	return false
}

func (c contentAdmin) getItem(w http.ResponseWriter, r *http.Request) {
	path, ok := contentPath(w, r)
	if !ok {
		return
	}
	versions, err := c.store.History(r.Context(), path)
	if err != nil {
		writeContentError(w, err)
		return
	}
	item := ContentItem{Path: path, Type: ContentItemType(contentstore.ItemType(path)), State: ContentStateUnpublished, Issues: []ContentIssue{}}
	var working *contentstore.Version
	for i, v := range versions {
		if i == 0 {
			item.LatestVersionId = ptr(v.ID)
		}
		switch v.State {
		case contentstore.StateDraft, contentstore.StateInReview:
			item.Open = ptr(toAPIVersion(v, true))
			item.State = ContentState(v.State)
			working = &versions[i]
		case contentstore.StatePublished:
			item.Published = ptr(toAPIVersion(v, true))
			if item.Open == nil {
				item.State = ContentStatePublished
				working = &versions[i]
			}
		}
	}
	if working != nil {
		item.Issues = toAPIIssues(bodyIssues(path, working.Body))
	}
	writeJSON(w, http.StatusOK, item)
}

func (c contentAdmin) history(w http.ResponseWriter, r *http.Request) {
	path, ok := contentPath(w, r)
	if !ok {
		return
	}
	versions, err := c.store.History(r.Context(), path)
	if err != nil {
		writeContentError(w, err)
		return
	}
	out := ContentVersionList{Items: make([]ContentVersion, 0, len(versions))}
	for _, v := range versions {
		out.Items = append(out.Items, toAPIVersion(v, false))
	}
	writeJSON(w, http.StatusOK, out)
}

func versionIDParam(r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.URL.Query().Get(name), 10, 64)
	return id, err == nil && id > 0
}

func invalidContentQuery(w http.ResponseWriter, names string) {
	writeJSON(w, http.StatusBadRequest, ContentError{Error: "invalid_query", Message: ptr(names + " é obrigatório e deve ser o id numérico de uma versão do item.")})
}

func (c contentAdmin) version(w http.ResponseWriter, r *http.Request) {
	path, ok := contentPath(w, r)
	if !ok {
		return
	}
	id, ok := versionIDParam(r, "versionId")
	if !ok {
		invalidContentQuery(w, "versionId")
		return
	}
	v, err := c.store.GetVersion(r.Context(), path, id)
	if err != nil {
		writeContentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toAPIVersion(v, true))
}

func (c contentAdmin) compare(w http.ResponseWriter, r *http.Request) {
	path, ok := contentPath(w, r)
	if !ok {
		return
	}
	from, ok1 := versionIDParam(r, "from")
	to, ok2 := versionIDParam(r, "to")
	if !ok1 || !ok2 {
		invalidContentQuery(w, "from e to")
		return
	}
	cmp, err := c.store.Compare(r.Context(), path, from, to)
	if err != nil {
		writeContentError(w, err)
		return
	}
	out := ContentComparison{From: toAPIVersion(cmp.From, false), To: toAPIVersion(cmp.To, false), Changed: cmp.Changed(), Lines: make([]ContentDiffLine, 0, len(cmp.Lines))}
	for _, l := range cmp.Lines {
		out.Lines = append(out.Lines, ContentDiffLine{Op: ContentDiffLineOp(l.Op), Text: l.Text})
	}
	writeJSON(w, http.StatusOK, out)
}
