//go:build linux && desktop

package main

/*
#cgo linux pkg-config: gtk+-3.0
#cgo !webkit2_41 pkg-config: webkit2gtk-4.0
#cgo webkit2_41 pkg-config: webkit2gtk-4.1
#include <webkit2/webkit2.h>

static gboolean overtexSpell(gpointer data) {
	WebKitWebContext *c = webkit_web_context_get_default();
	const gchar *langs[] = {"pt_BR", "en_US", NULL};
	webkit_web_context_set_spell_checking_languages(c, langs);
	webkit_web_context_set_spell_checking_enabled(c, TRUE);
	return G_SOURCE_REMOVE;
}

static void overtexEnableSpell(void) { g_idle_add(overtexSpell, NULL); }
*/
import "C"

// enableSpellcheck liga o corretor do WebKitGTK (hunspell via enchant) em
// português e inglês (S18). Roda no laço principal do GTK.
func enableSpellcheck() { C.overtexEnableSpell() }
