package i18n

// Growth: page links of the Links & UTM builder. The one server message an
// administrator can get when editing a page link directly.

var frLinkPages = map[string]string{
	"This page link is managed by its platform link. Edit the platform link instead.": "Ce lien de page est géré par son lien de plateforme. Modifiez plutôt le lien de plateforme.",
}

var esLinkPages = map[string]string{
	"This page link is managed by its platform link. Edit the platform link instead.": "Este enlace de página lo gestiona su enlace de plataforma. Edita el enlace de plataforma.",
}

func init() {
	for k, v := range frLinkPages {
		fr[k] = v
	}
	for k, v := range esLinkPages {
		es[k] = v
	}
	templates = buildTemplates()
}
