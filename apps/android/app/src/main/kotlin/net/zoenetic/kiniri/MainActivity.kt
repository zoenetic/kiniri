package net.zoenetic.kiniri

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import kotlinx.coroutines.launch

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        val settings = SettingsRepository(applicationContext)

        setContent {
            MaterialTheme(colorScheme = darkColorScheme()) {
                val url by settings.urlFlow.collectAsState(initial = SettingsRepository.DEFAULT_URL)
                val scope = rememberCoroutineScope()
                var showSettings by remember { mutableStateOf(false) }

                Scaffold(
                    topBar = {
                        KiniriTopBar(onOpenSettings = { showSettings = true })
                    }
                ) { padding ->
                    if (showSettings) {
                        SettingsScreen(
                            currentUrl = url,
                            onSave = { newUrl ->
                                scope.launch {
                                    settings.setUrl(newUrl)
                                    showSettings = false
                                }
                            },
                            onCancel = { showSettings = false },
                            modifier = Modifier.fillMaxSize().padding(padding),
                        )
                    } else {
                        ChatWebView(
                            url = url,
                            modifier = Modifier.fillMaxSize().padding(padding),
                        )
                    }
                }
            }
        }
    }
}
