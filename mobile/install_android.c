// JNI glue for in-app APK updates: hand the URL to Android's DownloadManager
// (public Downloads dir, visible notification, APK mime type). Tapping the
// finished download opens the package installer.
#ifdef __ANDROID__

#include <jni.h>
#include <stdint.h>

// clears a pending Java exception and reports failure
static int bail(JNIEnv *env) {
	if ((*env)->ExceptionCheck(env)) {
		(*env)->ExceptionClear(env);
		return 1;
	}
	return 0;
}

int64_t enqueueApk(uintptr_t jni_env, uintptr_t ctx, const char *url, const char *name) {
	JNIEnv *env = (JNIEnv *)jni_env;
	jobject context = (jobject)ctx;

	// Uri uri = Uri.parse(url);
	jclass uriClass = (*env)->FindClass(env, "android/net/Uri");
	if (bail(env) || uriClass == NULL) return 0;
	jmethodID parse = (*env)->GetStaticMethodID(env, uriClass, "parse",
		"(Ljava/lang/String;)Landroid/net/Uri;");
	jstring jurl = (*env)->NewStringUTF(env, url);
	jobject uri = (*env)->CallStaticObjectMethod(env, uriClass, parse, jurl);
	if (bail(env) || uri == NULL) return 0;

	// DownloadManager.Request req = new DownloadManager.Request(uri);
	jclass reqClass = (*env)->FindClass(env, "android/app/DownloadManager$Request");
	if (bail(env) || reqClass == NULL) return 0;
	jmethodID reqInit = (*env)->GetMethodID(env, reqClass, "<init>", "(Landroid/net/Uri;)V");
	jobject req = (*env)->NewObject(env, reqClass, reqInit, uri);
	if (bail(env) || req == NULL) return 0;

	// req.setMimeType("application/vnd.android.package-archive");
	jmethodID setMime = (*env)->GetMethodID(env, reqClass, "setMimeType",
		"(Ljava/lang/String;)Landroid/app/DownloadManager$Request;");
	(*env)->CallObjectMethod(env, req, setMime,
		(*env)->NewStringUTF(env, "application/vnd.android.package-archive"));
	if (bail(env)) return 0;

	// req.setTitle(name);
	jmethodID setTitle = (*env)->GetMethodID(env, reqClass, "setTitle",
		"(Ljava/lang/CharSequence;)Landroid/app/DownloadManager$Request;");
	(*env)->CallObjectMethod(env, req, setTitle, (*env)->NewStringUTF(env, name));
	if (bail(env)) return 0;

	// req.setNotificationVisibility(VISIBILITY_VISIBLE_NOTIFY_COMPLETED);
	jmethodID setVis = (*env)->GetMethodID(env, reqClass, "setNotificationVisibility",
		"(I)Landroid/app/DownloadManager$Request;");
	(*env)->CallObjectMethod(env, req, setVis, 1);
	if (bail(env)) return 0;

	// req.setDestinationInExternalFilesDir(context, DIRECTORY_DOWNLOADS, name):
	// app-scoped dir, so no other app can swap the APK between download and
	// install (the public Downloads dir allowed that on older Androids). The
	// installer still re-verifies the update signature against the installed
	// app, so a swapped file could at worst masquerade as a different package.
	jmethodID setDest = (*env)->GetMethodID(env, reqClass, "setDestinationInExternalFilesDir",
		"(Landroid/content/Context;Ljava/lang/String;Ljava/lang/String;)Landroid/app/DownloadManager$Request;");
	(*env)->CallObjectMethod(env, req, setDest, context,
		(*env)->NewStringUTF(env, "Download"), (*env)->NewStringUTF(env, name));
	if (bail(env)) return 0;

	// DownloadManager dm = (DownloadManager) context.getSystemService("download");
	jclass ctxClass = (*env)->GetObjectClass(env, context);
	jmethodID getSS = (*env)->GetMethodID(env, ctxClass, "getSystemService",
		"(Ljava/lang/String;)Ljava/lang/Object;");
	jobject dm = (*env)->CallObjectMethod(env, context, getSS,
		(*env)->NewStringUTF(env, "download"));
	if (bail(env) || dm == NULL) return 0;

	// long id = dm.enqueue(req);
	jclass dmClass = (*env)->GetObjectClass(env, dm);
	jmethodID enqueue = (*env)->GetMethodID(env, dmClass, "enqueue",
		"(Landroid/app/DownloadManager$Request;)J");
	jlong id = (*env)->CallLongMethod(env, dm, enqueue, req);
	if (bail(env)) return 0;

	return (int64_t)id;
}

// installDownloaded launches the package installer for a finished download.
// Returns 1 when the installer was started, 0 while the download is still
// running (uri not available yet), -1 on a Java exception. The notification
// tap is unreliable across OEM skins (the install-unknown-apps grant goes to
// the Downloads provider, not us), so the app fires the intent itself.
int installDownloaded(uintptr_t jni_env, uintptr_t ctx, int64_t id) {
	JNIEnv *env = (JNIEnv *)jni_env;
	jobject context = (jobject)ctx;

	jclass ctxClass = (*env)->GetObjectClass(env, context);
	jmethodID getSS = (*env)->GetMethodID(env, ctxClass, "getSystemService",
		"(Ljava/lang/String;)Ljava/lang/Object;");
	jobject dm = (*env)->CallObjectMethod(env, context, getSS,
		(*env)->NewStringUTF(env, "download"));
	if (bail(env) || dm == NULL) return -1;

	// Uri uri = dm.getUriForDownloadedFile(id); null until SUCCESSFUL
	jclass dmClass = (*env)->GetObjectClass(env, dm);
	jmethodID getUri = (*env)->GetMethodID(env, dmClass, "getUriForDownloadedFile",
		"(J)Landroid/net/Uri;");
	jobject uri = (*env)->CallObjectMethod(env, dm, getUri, (jlong)id);
	if (bail(env)) return -1;
	if (uri == NULL) return 0;

	// Intent in = new Intent(ACTION_VIEW).setDataAndType(uri, apk)
	//     .addFlags(NEW_TASK | GRANT_READ_URI_PERMISSION);
	jclass intentClass = (*env)->FindClass(env, "android/content/Intent");
	if (bail(env) || intentClass == NULL) return -1;
	jmethodID intentInit = (*env)->GetMethodID(env, intentClass, "<init>",
		"(Ljava/lang/String;)V");
	jobject intent = (*env)->NewObject(env, intentClass, intentInit,
		(*env)->NewStringUTF(env, "android.intent.action.VIEW"));
	if (bail(env) || intent == NULL) return -1;
	jmethodID setDT = (*env)->GetMethodID(env, intentClass, "setDataAndType",
		"(Landroid/net/Uri;Ljava/lang/String;)Landroid/content/Intent;");
	(*env)->CallObjectMethod(env, intent, setDT, uri,
		(*env)->NewStringUTF(env, "application/vnd.android.package-archive"));
	if (bail(env)) return -1;
	jmethodID addFlags = (*env)->GetMethodID(env, intentClass, "addFlags",
		"(I)Landroid/content/Intent;");
	(*env)->CallObjectMethod(env, intent, addFlags, 0x10000001);
	if (bail(env)) return -1;

	// context.startActivity(intent);
	jmethodID startAct = (*env)->GetMethodID(env, ctxClass, "startActivity",
		"(Landroid/content/Intent;)V");
	(*env)->CallVoidMethod(env, context, startAct, intent);
	if (bail(env)) return -1;
	return 1;
}

#endif
