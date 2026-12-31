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

int enqueueApk(uintptr_t jni_env, uintptr_t ctx, const char *url, const char *name) {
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

	// req.setDestinationInExternalPublicDir(Environment.DIRECTORY_DOWNLOADS, name);
	jmethodID setDest = (*env)->GetMethodID(env, reqClass, "setDestinationInExternalPublicDir",
		"(Ljava/lang/String;Ljava/lang/String;)Landroid/app/DownloadManager$Request;");
	(*env)->CallObjectMethod(env, req, setDest,
		(*env)->NewStringUTF(env, "Download"), (*env)->NewStringUTF(env, name));
	if (bail(env)) return 0;

	// DownloadManager dm = (DownloadManager) context.getSystemService("download");
	jclass ctxClass = (*env)->GetObjectClass(env, context);
	jmethodID getSS = (*env)->GetMethodID(env, ctxClass, "getSystemService",
		"(Ljava/lang/String;)Ljava/lang/Object;");
	jobject dm = (*env)->CallObjectMethod(env, context, getSS,
		(*env)->NewStringUTF(env, "download"));
	if (bail(env) || dm == NULL) return 0;

	// dm.enqueue(req);
	jclass dmClass = (*env)->GetObjectClass(env, dm);
	jmethodID enqueue = (*env)->GetMethodID(env, dmClass, "enqueue",
		"(Landroid/app/DownloadManager$Request;)J");
	(*env)->CallLongMethod(env, dm, enqueue, req);
	if (bail(env)) return 0;

	return 1;
}

#endif
