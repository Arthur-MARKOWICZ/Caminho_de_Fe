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
