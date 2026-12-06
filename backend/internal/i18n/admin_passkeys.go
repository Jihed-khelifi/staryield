package i18n

// Admin console: passkeys (WebAuthn) as a second factor and the sign-in method
// switch. The console itself is English only; the API messages are translated
// like every other server message. Merged into the main catalogues at start-up.

var frAdminPasskeys = map[string]string{
	"Choose the authenticator app or passkeys.":                                      "Choisissez l'application d'authentification ou les clés d'accès.",
	"Enter the 6-digit code from your authenticator app.":                            "Saisissez le code à 6 chiffres de votre application d'authentification.",
	"Enter the 6-digit code or use your passkey.":                                    "Saisissez le code à 6 chiffres ou utilisez votre clé d'accès.",
	"Give the passkey a name.":                                                       "Donnez un nom à la clé d'accès.",
	"Passkeys are not your sign-in method.":                                          "Les clés d'accès ne sont pas votre méthode de connexion.",
	"Register a passkey before switching to passkeys.":                               "Enregistrez une clé d'accès avant de passer aux clés d'accès.",
	"Start the passkey step again.":                                                  "Recommencez l'étape de la clé d'accès.",
	"The name can be at most 60 characters.":                                         "Le nom peut comporter 60 caractères au maximum.",
	"This is your only passkey. Switch to the authenticator app before removing it.": "C'est votre seule clé d'accès. Passez à l'application d'authentification avant de la supprimer.",
	"This passkey is already registered.":                                            "Cette clé d'accès est déjà enregistrée.",
	"We could not verify this passkey. Try adding it again.":                         "Nous n'avons pas pu vérifier cette clé d'accès. Réessayez de l'ajouter.",
	"We could not verify your passkey. Try again or use a recovery code.":            "Nous n'avons pas pu vérifier votre clé d'accès. Réessayez ou utilisez un code de récupération.",
	"You can register at most 10 passkeys. Remove one first.":                        "Vous pouvez enregistrer 10 clés d'accès au maximum. Supprimez-en une d'abord.",
	"Passkey not found.":                                                             "Clé d'accès introuvable.",
}

var esAdminPasskeys = map[string]string{
	"Choose the authenticator app or passkeys.":                                      "Elige la aplicación de autenticación o las claves de acceso.",
	"Enter the 6-digit code from your authenticator app.":                            "Introduce el código de 6 dígitos de tu aplicación de autenticación.",
	"Enter the 6-digit code or use your passkey.":                                    "Introduce el código de 6 dígitos o usa tu clave de acceso.",
	"Give the passkey a name.":                                                       "Ponle un nombre a la clave de acceso.",
	"Passkeys are not your sign-in method.":                                          "Las claves de acceso no son tu método de inicio de sesión.",
	"Register a passkey before switching to passkeys.":                               "Registra una clave de acceso antes de cambiar a claves de acceso.",
	"Start the passkey step again.":                                                  "Vuelve a empezar el paso de la clave de acceso.",
	"The name can be at most 60 characters.":                                         "El nombre puede tener 60 caracteres como máximo.",
	"This is your only passkey. Switch to the authenticator app before removing it.": "Es tu única clave de acceso. Cambia a la aplicación de autenticación antes de eliminarla.",
	"This passkey is already registered.":                                            "Esta clave de acceso ya está registrada.",
	"We could not verify this passkey. Try adding it again.":                         "No pudimos verificar esta clave de acceso. Intenta añadirla de nuevo.",
	"We could not verify your passkey. Try again or use a recovery code.":            "No pudimos verificar tu clave de acceso. Inténtalo de nuevo o usa un código de recuperación.",
	"You can register at most 10 passkeys. Remove one first.":                        "Puedes registrar 10 claves de acceso como máximo. Elimina una primero.",
	"Passkey not found.":                                                             "Clave de acceso no encontrada.",
}

func init() {
	for k, v := range frAdminPasskeys {
		fr[k] = v
	}
	for k, v := range esAdminPasskeys {
		es[k] = v
	}
	templates = buildTemplates()
}
