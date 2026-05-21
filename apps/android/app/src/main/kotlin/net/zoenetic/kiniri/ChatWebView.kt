package net.zoenetic.kiniri

import android.annotation.SuppressLint
import android.content.Context
import android.net.Uri
import android.webkit.ValueCallback
import android.webkit.WebChromeClient
import android.webkit.WebView
import android.webkit.WebViewClient
import androidx.activity.compose.ManagedActivityResultLauncher
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.viewinterop.AndroidView

@Composable
fun ChatWebView(url: String, modifier: Modifier = Modifier) {
    val context = LocalContext.current
    val fileChooserCallback = remember { mutableStateOf<ValueCallback<Array<Uri>>?>(null) }

    val fileLauncher = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.GetMultipleContents()
    ) { uris: List<Uri> ->
        fileChooserCallback.value?.onReceiveValue(uris.toTypedArray())
        fileChooserCallback.value = null
    }

    val webView = remember { buildWebView(context, fileChooserCallback, fileLauncher) }

    DisposableEffect(url) {
        if (webView.url != url) {
            webView.loadUrl(url)
        }
        onDispose { }
    }

    AndroidView(factory = { webView }, modifier = modifier)
}

@SuppressLint("SetJavaScriptEnabled")
private fun buildWebView(
    context: Context,
    chooserCallback: androidx.compose.runtime.MutableState<ValueCallback<Array<Uri>>?>,
    launcher: ManagedActivityResultLauncher<String, List<Uri>>,
): WebView = WebView(context).apply {
    settings.apply {
        javaScriptEnabled = true
        domStorageEnabled = true
        databaseEnabled = true
        loadWithOverviewMode = true
        useWideViewPort = true
        allowFileAccess = true
        mediaPlaybackRequiresUserGesture = false
        userAgentString = "$userAgentString Kiniri/0.1"
    }
    webViewClient = WebViewClient()
    webChromeClient = object : WebChromeClient() {
        override fun onShowFileChooser(
            webView: WebView,
            filePathCallback: ValueCallback<Array<Uri>>,
            fileChooserParams: FileChooserParams,
        ): Boolean {
            chooserCallback.value?.onReceiveValue(null)
            chooserCallback.value = filePathCallback
            val mime = fileChooserParams.acceptTypes.firstOrNull()?.takeIf { it.isNotBlank() } ?: "*/*"
            launcher.launch(mime)
            return true
        }
    }
}
