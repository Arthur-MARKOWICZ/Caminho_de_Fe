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
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.platform.LocalContext
import android.content.ActivityNotFoundException
import android.content.Intent
import android.net.Uri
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
import androidx.navigation.NavBackStackEntry
import androidx.navigation.NavGraphBuilder
import androidx.navigation.NavType
import androidx.navigation.navArgument
import com.caminhosdafe.app.screens.AccountScreen
import com.caminhosdafe.app.screens.DevotionScreen
import com.caminhosdafe.app.screens.SinScreen
import com.caminhosdafe.app.screens.SinsScreen
import com.caminhosdafe.app.screens.VirtueScreen
import com.caminhosdafe.app.screens.VirtuesScreen
import com.caminhosdafe.app.screens.DevotionsScreen
import com.caminhosdafe.app.screens.AuthMode
import com.caminhosdafe.app.screens.AuthScreen
import com.caminhosdafe.app.screens.HomeScreen
import com.caminhosdafe.app.screens.*
import com.caminhosdafe.app.ui.LocalOpen
import com.caminhosdafe.app.ui.NotFound
import com.caminhosdafe.app.ui.ErrorState
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.data.Outcome
import com.caminhosdafe.data.SessionState
import com.caminhosdafe.domain.FailureKind
import com.caminhosdafe.domain.ActivityPath
import com.caminhosdafe.domain.LinkTarget
import com.caminhosdafe.domain.failureKindOf
import com.caminhosdafe.domain.privacyUrl
import com.caminhosdafe.domain.resolveLink

/** Cada aba tem o seu grafo (e a sua pilha); as telas de conteúdo abertas de uma aba ficam na pilha dela. */
private enum class Tab(val graph: String, val start: String, val label: Int) {
    Home("inicio", "inicio/home", R.string.tab_home),
    Search("busca", "busca/inicio", R.string.tab_search),
    Review("revisar", "revisar/inicio", R.string.tab_review),
    Library("biblioteca", "biblioteca/inicio", R.string.tab_library),
    Favorites("favoritos", "favoritos/inicio", R.string.tab_favorites),
}

@Composable
fun CaminhosApp(repo: AppRepository, openUrl: ((String) -> Unit)? = null) {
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
        if (session is SessionState.Loading) Opening(failure) { attempt++ } else Shell(repo, openUrl)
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
private fun Shell(repo: AppRepository, openUrl: ((String) -> Unit)?) {
    val nav = rememberNavController()
    val context = LocalContext.current
    val browser = openUrl ?: { url ->
        try { context.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(url)).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)) } catch (_: ActivityNotFoundException) {}
    }
    // Um só lugar decide o destino de todo link: tela nativa na aba atual, navegador (https) ou "não encontrada".
    val open: (String) -> Unit = { target ->
        if (target == "/privacidade") browser(privacyUrl(BuildConfig.API_URL))
        else when (val link = resolveLink(target)) {
            is LinkTarget.External -> browser(link.url)
            is LinkTarget.Native -> nav.openPath(link.path)
            is LinkTarget.Unknown -> nav.openPath("/nao-encontrada")
            LinkTarget.Inert -> Unit
        }
    }
    CompositionLocalProvider(LocalOpen provides open) {
        Scaffold(
            containerColor = MaterialTheme.colorScheme.background,
            bottomBar = { BottomBar(nav) },
        ) { padding ->
            NavHost(nav, startDestination = Tab.Home.graph, modifier = Modifier.padding(padding)) {
                navigation(startDestination = Tab.Home.start, route = Tab.Home.graph) {
                    composable(Tab.Home.start) { HomeScreen(repo, onAccount = { nav.navigate("inicio/conta") }, onTab = { nav.switchTab(it) }) }
                    composable("inicio/conta") { AccountScreen(repo, onSignedOut = { nav.popBackStack() }) }
                    contentRoutes(Tab.Home.graph, repo, nav)
                }
                navigation(startDestination = Tab.Search.start, route = Tab.Search.graph) {
                    composable(Tab.Search.start) { SearchScreen(repo) }
                    contentRoutes(Tab.Search.graph, repo, nav)
                }
                navigation(startDestination = Tab.Review.start, route = Tab.Review.graph) {
                    composable(Tab.Review.start) { ReviewScreen(repo) }
                    contentRoutes(Tab.Review.graph, repo, nav)
                }
                navigation(startDestination = Tab.Library.start, route = Tab.Library.graph) {
                    composable(Tab.Library.start) { LibraryScreen(repo) }
                    contentRoutes(Tab.Library.graph, repo, nav)
                }
                navigation(startDestination = Tab.Favorites.start, route = Tab.Favorites.graph) {
                    composable(Tab.Favorites.start) { FavoritesScreen(repo) }
                    contentRoutes(Tab.Favorites.graph, repo, nav)
                }
            }
        }
    }
}

private fun NavBackStackEntry.arg(name: String) = arguments?.getString(name).orEmpty()

private fun lessonAt(e: NavBackStackEntry) = ActivityPath(e.arg("trailId"), e.arg("courseId"), e.arg("moduleId"), e.arg("lessonId"))

/** As rotas do site, repetidas no grafo de cada aba para o conteúdo abrir dentro da pilha de quem o abriu. */
private fun NavGraphBuilder.contentRoutes(p: String, repo: AppRepository, nav: NavHostController) {
    val modules = "$p/trilhas/{trailId}/cursos/{courseId}/modulos/{moduleId}"
    composable("$p/trilhas/{trailId}") { TrailScreen(repo, it.arg("trailId")) }
    composable("$p/trilhas/{trailId}/cursos/{courseId}") { CourseScreen(repo, it.arg("trailId"), it.arg("courseId")) }
    composable(modules) { ModuleScreen(repo, it.arg("trailId"), it.arg("courseId"), it.arg("moduleId")) }
    composable("$modules/licoes/{lessonId}") { LessonScreen(repo, lessonAt(it)) }
    composable("$modules/licoes/{lessonId}/quiz") { QuizScreen(repo, lessonAt(it)) }
    composable("$p/biblioteca/{entryId}") { LibraryEntryScreen(repo, it.arg("entryId")) }
    composable("$p/glossario") { GlossaryScreen(repo, null) }
    composable("$p/glossario/{termId}") { GlossaryScreen(repo, it.arg("termId")) }
    composable("$p/linha-do-tempo") { TimelineScreen(repo) }
    composable("$p/linha-do-tempo/{eventId}") { TimelineEventScreen(repo, it.arg("eventId")) }
    composable("$p/oracoes") { PrayersScreen(repo) }
    composable("$p/oracoes/{prayerId}") { PrayerScreen(repo, it.arg("prayerId")) }
    composable("$p/santos") { SaintsScreen(repo) }
    composable("$p/santos/{saintId}") { SaintScreen(repo, it.arg("saintId")) }
    composable("$p/pecados-capitais") { SinsScreen(repo) }
    composable("$p/pecados-capitais/{sinId}") { SinScreen(repo, it.arg("sinId")) }
    composable("$p/virtudes") { VirtuesScreen(repo) }
    composable("$p/virtudes/{virtueId}") { VirtueScreen(repo, it.arg("virtueId")) }
    composable("$p/devocoes") { DevotionsScreen(repo) }
    composable("$p/devocoes/{devotionId}") { DevotionScreen(repo, it.arg("devotionId")) }
    composable("$p/entrar") { AuthScreen(AuthMode.SignIn, repo, onDone = { nav.popBackStack() }, onOther = { nav.swapAuth("$p/entrar", "$p/criar-conta") }) }
    composable("$p/criar-conta") { AuthScreen(AuthMode.SignUp, repo, onDone = { nav.popBackStack() }, onOther = { nav.swapAuth("$p/criar-conta", "$p/entrar") }) }
    composable("$p/nao-encontrada") { NotFound(stringResource(R.string.page_not_found)) }
}

private val tabRoots = mapOf("/" to Tab.Home, "/busca" to Tab.Search, "/revisar" to Tab.Review, "/biblioteca" to Tab.Library, "/favoritos" to Tab.Favorites)

/** Abre um caminho do site na aba atual; a raiz de uma aba troca de aba (ou volta ao começo dela). */
private fun NavHostController.openPath(path: String) {
    val current = currentBackStackEntry?.destination?.hierarchy?.mapNotNull { it.route }?.firstOrNull { r -> Tab.entries.any { it.graph == r } } ?: Tab.Home.graph
    val root = tabRoots[path]
    when {
        root == null -> navigate(current + path)
        root.graph == current -> popBackStack(root.start, inclusive = false)
        else -> switchTab(root.graph)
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
