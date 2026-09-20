package com.redshift.desktop.ui.components

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.Dp
import com.redshift.desktop.ui.theme.RedSpace
import com.redshift.desktop.ui.theme.RedType
import com.redshift.desktop.ui.theme.VpnColors

/** Vertical screen container: 24dp / 20dp content padding. Background owned by [SceneBackdrop]. */
@Composable
fun Screen(
    modifier: Modifier = Modifier,
    scrollable: Boolean = true,
    imageBackground: Boolean = false,
    horizontalPadding: Dp = RedSpace.Xl,
    verticalPadding: Dp = RedSpace.L,
    content: @Composable ColumnScope.() -> Unit
) {
    SceneBackdrop(
        imageBackground = imageBackground,
        modifier = modifier.fillMaxSize()
    ) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .then(if (scrollable) Modifier.verticalScroll(rememberScrollState()) else Modifier)
                .padding(horizontal = horizontalPadding, vertical = verticalPadding),
            content = content
        )
    }
}

/** Screen title row: [RedType.Display] title with optional trailing actions. */
@Composable
fun ScreenHeader(
    title: String,
    modifier: Modifier = Modifier,
    actions: @Composable RowScope.() -> Unit = {}
) {
    Row(
        modifier = modifier.fillMaxWidth(),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Text(
            text = title,
            style = RedType.Display,
            color = VpnColors.TextPrimary,
            modifier = Modifier.weight(1f)
        )
        Row(
            horizontalArrangement = Arrangement.spacedBy(RedSpace.Xs),
            verticalAlignment = Alignment.CenterVertically,
            content = actions
        )
    }
}