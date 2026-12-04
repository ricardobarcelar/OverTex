//go:build linux && desktop

package main

/*
#cgo linux pkg-config: gtk+-3.0
#include <gtk/gtk.h>

static GMutex clipMu;
static gchar *clipBuf;
static gsize clipLen;
static int clipState; // 0 parado, 1 pedindo, 2 pronto

static void overtexGotImage(GtkClipboard *cb, GdkPixbuf *pix, gpointer u) {
	g_mutex_lock(&clipMu);
	if (pix == NULL || !gdk_pixbuf_save_to_buffer(pix, &clipBuf, &clipLen, "png", NULL, NULL)) {
		clipBuf = NULL;
		clipLen = 0;
	}
	clipState = 2;
	g_mutex_unlock(&clipMu);
}

static gboolean overtexReqImage(gpointer u) {
	gtk_clipboard_request_image(gtk_clipboard_get(GDK_SELECTION_CLIPBOARD), overtexGotImage, NULL);
	return G_SOURCE_REMOVE;
}

static void overtexClipRequest(void) {
	g_mutex_lock(&clipMu);
	g_free(clipBuf);
	clipBuf = NULL;
	clipLen = 0;
	clipState = 1;
	g_mutex_unlock(&clipMu);
	g_idle_add(overtexReqImage, NULL);
}

static int overtexClipTake(gchar **buf, gsize *len) {
	g_mutex_lock(&clipMu);
	int st = clipState;
	if (st == 2) {
		*buf = clipBuf;
		*len = clipLen;
		clipBuf = NULL;
		clipState = 0;
	}
	g_mutex_unlock(&clipMu);
	return st;
}
*/
import "C"

import (
	"time"
	"unsafe"
)

// clipboardImage lê a imagem da área de transferência (PNG) pelo GTK (S23):
// o WebKitGTK nem sempre entrega imagens coladas ao JavaScript.
func clipboardImage() []byte {
	C.overtexClipRequest()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		var buf *C.gchar
		var n C.gsize
		if C.overtexClipTake(&buf, &n) == 2 {
			if buf == nil {
				return nil
			}
			defer C.g_free(C.gpointer(buf))
			return C.GoBytes(unsafe.Pointer(buf), C.int(n))
		}
		time.Sleep(20 * time.Millisecond)
	}
	return nil
}
