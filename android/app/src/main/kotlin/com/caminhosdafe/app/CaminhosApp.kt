package com.caminhosdafe.app

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.navigation.NavDestination.Companion.hierarchy
import androidx.navigation.NavGraph.Companion.findStartDestination
import androidx.navigation.NavHostController
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.navigation
import androidx.navigation.compose.rememberNavController
import androidx.navigation.navArgument
import androidx.navigation.NavType
import com.caminhosdafe.app.screens.AccountScreen
import com.caminhosdafe.app.screens.AuthMode
import com.caminhosdafe.app.screens.AuthScreen
import com.caminhosdafe.app.screens.HomeScreen
import com.caminhosdafe.app.ui.ComingSoon
import com.caminhosdafe.app.ui.ErrorState
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.data.Outcome
import com.caminhosdafe.data.SessionState
import com.caminhosdafe.domain.FailureKind
import com.caminhosdafe.domain.failureKindOf

/** Cada aba tem o seu grafo (e a sua pilha); Busca, Revisar, Biblioteca e Favoritos são "em breve". */
private enum class Tab(val graph: String, val start: String, val label: Int) {
    Home("inicio", "inicio/home", R.string.tab_home),
    Search("busca", "busca/inicio", R.string.tab_search),
    Review("revisar", "revisar/inicio", R.string.tab_review),
    Library("biblioteca", "biblioteca/inicio", R.string.tab_library),
    Favorites("favoritos", "favoritos/inicio", R.string.tab_favorites),
}

private const val SOON = "inicio/em-breve/{title}"

@Composable
fun CaminhosApp(repo: AppRepository) {
    val session by repo.session.collectAsStateWithLifecycle()
    var failure by remember { mutableStateOf<FailureKind?>(null) }
    var attempt by remember { mutableIntStateOf(0) }

    LaunchedEffect(attempt) {
        if (repo.session.value is SessionState.Loading) {
            failure = null
            (repo.restore() as? Outcome.Failed)?.let { failure = failureKindOf(it.status) }
        }
    }

    Surface(Modifier.fillMaxSize(), color = MaterialTheme.colorScheme.background) {
        if (session is SessionState.Loading) Opening(failure) { attempt++ } else Shell(repo)
    }
}

/** Abertura: marca enquanto a sessão é restaurada; nunca o formulário primeiro. */
@Composable
private fun Opening(failure: FailureKind?, onRetry: () -> Unit) {
    Column(Modifier.fillMaxSize().padding(24.dp), verticalArrangement = Arrangement.Center) {
        Text(stringResource(R.string.brand_line1), style = MaterialTheme.typography.headlineLarge)
        Text(stringResource(R.string.brand_line2), style = MaterialTheme.typography.headlineLarge)
        if (failure == null) {
            Text(
                stringResource(R.string.opening_loading),
                Modifier.padding(top = 24.dp),
                style = MaterialTheme.typography.labelLarge,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        } else {
            ErrorState(failure, onRetry)
        }
    }
}

@Composable
private fun Shell(repo: AppRepository) {
    val nav = rememberNavController()
    Scaffold(
        containerColor = MaterialTheme.colorScheme.background,
        bottomBar = { BottomBar(nav) },
    ) { padding ->
        NavHost(nav, startDestination = Tab.Home.graph, modifier = Modifier.padding(padding)) {
            navigation(startDestination = Tab.Home.start, route = Tab.Home.graph) {
                composable(Tab.Home.start) {
                    HomeScreen(
                        repo,
                        onSignIn = { nav.navigate("inicio/entrar") },
                        onSignUp = { nav.navigate("inicio/criar-conta") },
                        onAccount = { nav.navigate("inicio/conta") },
                        onSoon = { title -> nav.navigate("inicio/em-breve/${android.net.Uri.encode(title)}") },
                        onTab = { nav.switchTab(it) },
                    )
                }
                composable("inicio/entrar") {
                    AuthScreen(AuthMode.SignIn, repo, onDone = { nav.popBackStack() }, onOther = { nav.swapAuth("inicio/entrar", "inicio/criar-conta") })
                }
                composable("inicio/criar-conta") {
                    AuthScreen(AuthMode.SignUp, repo, onDone = { nav.popBackStack() }, onOther = { nav.swapAuth("inicio/criar-conta", "inicio/entrar") })
                }
                composable("inicio/conta") {
                    AccountScreen(
                        repo,
                        onSignIn = { nav.navigate("inicio/entrar") },
                        onSignUp = { nav.navigate("inicio/criar-conta") },
                        onSignedOut = { nav.popBackStack() },
                    )
                }
                composable(SOON, listOf(navArgument("title") { type = NavType.StringType })) { entry ->
                    ComingSoon(entry.arguments?.getString("title").orEmpty())
                }
            }
            Tab.entries.drop(1).forEach { tab ->
                navigation(startDestination = tab.start, route = tab.graph) {
                    composable(tab.start) { ComingSoon(stringResource(tab.label)) }
                }
            }
        }
    }
}

/** Troca de aba mantendo a pilha de cada uma; voltar a partir de outra aba leva ao Início. */
private fun NavHostController.switchTab(graph: String) = navigate(graph) {
    popUpTo(this@switchTab.graph.findStartDestination().id) { saveState = true }
    launchSingleTop = true
    restoreState = true
}

/** Entrar e Criar conta se alternam sem empilhar: voltar ainda leva à tela de origem. */
private fun NavHostController.swapAuth(from: String, to: String) = navigate(to) { popUpTo(from) { inclusive = true } }

@Composable
private fun BottomBar(nav: NavHostController) {
    val navLabel = stringResource(R.string.main_nav)
    val destination = nav.currentBackStackEntryAsState().value?.destination
    Column {
        HorizontalDivider(thickness = 2.dp, color = MaterialTheme.colorScheme.outline)
        NavigationBar(
            Modifier.semantics { contentDescription = navLabel },
            containerColor = MaterialTheme.colorScheme.background,
            tonalElevation = 0.dp,
        ) {
            Tab.entries.forEach { tab ->
                NavigationBarItem(
                    selected = destination?.hierarchy?.any { it.route == tab.graph } == true,
                    onClick = { nav.switchTab(tab.graph) },
                    icon = {},
                    label = { Text(stringResource(tab.label), style = MaterialTheme.typography.labelSmall, maxLines = 1) },
                    alwaysShowLabel = true,
                )
            }
        }
    }
}
