//go:build linux

package main

/*
#cgo linux pkg-config: gtk+-3.0 webkit2gtk-4.1
#include <gtk/gtk.h>
#include <webkit2/webkit2.h>

// WebKitGTK keeps the camera off unless it's turned on in the web view's settings, and
// then refuses each page's request for it unless the app allows it. Wails turns on
// neither, so this finds the web view in the app's window and does both. Only the
// camera and microphone are allowed: the page asks for the camera alone
static gboolean onPermission(WebKitWebView *view, WebKitPermissionRequest *request, gpointer data) {
	if (WEBKIT_IS_USER_MEDIA_PERMISSION_REQUEST(request)) {
		webkit_permission_request_allow(request);
		return TRUE;
	}
	return FALSE;
}

static void allowIn(GtkWidget *widget, gpointer data) {
	if (WEBKIT_IS_WEB_VIEW(widget)) {
		WebKitSettings *settings = webkit_web_view_get_settings(WEBKIT_WEB_VIEW(widget));
		webkit_settings_set_enable_media_stream(settings, TRUE);
		webkit_settings_set_enable_mediasource(settings, TRUE);
		g_signal_connect(widget, "permission-request", G_CALLBACK(onPermission), NULL);
	} else if (GTK_IS_CONTAINER(widget)) {
		gtk_container_forall(GTK_CONTAINER(widget), allowIn, NULL);
	}
}

// On GTK's own thread, as every GTK call must be
static gboolean allowCameraNow(gpointer data) {
	GList *windows = gtk_window_list_toplevels();
	for (GList *w = windows; w != NULL; w = w->next) {
		allowIn(GTK_WIDGET(w->data), NULL);
	}
	g_list_free(windows);
	return G_SOURCE_REMOVE;
}

static void allowCamera(void) {
	g_idle_add(allowCameraNow, NULL);
}
*/
import "C"

import "context"

// Turns the camera on in the web view, once the page has loaded; it's only asked for
// when Start camera is clicked
func allowCamera(ctx context.Context) {
	C.allowCamera()
}
