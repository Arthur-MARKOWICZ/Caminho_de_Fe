package httpapi

import "caminho-de-fe/backend/internal/contentruntime"

func toAPIEditorial(ed contentruntime.Editorial) Editorial {
	refs := make([]Reference, 0, len(ed.References))
	for _, ref := range ed.References {
		refs = append(refs, Reference{
			Kind:     ReferenceKind(ref.Kind),
			Citation: ref.Citation,
			Url:      optionalString(ref.URL),
		})
	}
	return Editorial{
		Nature:         EditorialNature(ed.Nature),
		References:     refs,
		Editor:         optionalString(ed.Editor),
		Theme:          optionalString(ed.Theme),
		PublishedOn:    optionalString(ed.PublishedOn),
		LastReviewedOn: optionalString(ed.LastReviewedOn),
		Status:         EditorialStatus(ed.Status),
	}
}

// toAPIRelated never returns nil: the contract says an empty list, not null.
func toAPIRelated(in []contentruntime.Related) RelatedItems {
	out := make(RelatedItems, 0, len(in))
	for _, r := range in {
		out = append(out, RelatedItem{Kind: RelatedKind(r.Kind), Id: r.ID, Title: r.Title, Path: r.Path})
	}
	return out
}
