package com.github.yuanzhe_99.mygo_ui.mobile.androidstyle

import android.R.color as Tone
import android.app.Activity
import android.app.Application
import android.content.res.Resources
import android.os.Build
import android.os.Bundle
import androidx.window.layout.FoldingFeature
import androidx.window.layout.WindowInfoTracker
import dev.mygo.Native
import dev.mygo.NativeCloser
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.awaitCancellation
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.launch

/** Creates an independent observer for the mounting window. */
fun makeDisplay(): Display = AndroidDisplay()

/** Reads resource colors and follows the current activity across recreation and headless starts. */
private class AndroidDisplay : Display {
    /** Returns the four tone scales in increasing Android resource index order. */
    override fun colors(): Tones {
        if (Build.VERSION.SDK_INT < 31) return Tones()
        val ctx = Native.context
        fun scale(vararg ids: Int) = ids.map { ctx.getColor(it).toUInt() }
        return try {
            Tones(
                accent = scale(Tone.system_accent1_0, Tone.system_accent1_100, Tone.system_accent1_200,
                    Tone.system_accent1_600, Tone.system_accent1_700, Tone.system_accent1_800, Tone.system_accent1_900),
                secondary = scale(Tone.system_accent2_100, Tone.system_accent2_700, Tone.system_accent2_900),
                neutral = scale(Tone.system_neutral1_0, Tone.system_neutral1_10, Tone.system_neutral1_50,
                    Tone.system_neutral1_100, Tone.system_neutral1_200, Tone.system_neutral1_700,
                    Tone.system_neutral1_800, Tone.system_neutral1_900, Tone.system_neutral1_1000),
                variant = scale(Tone.system_neutral2_200, Tone.system_neutral2_400,
                    Tone.system_neutral2_500, Tone.system_neutral2_700),
            )
        } catch (_: Resources.NotFoundException) {
            Tones()
        }
    }

    /** Owns one Jetpack collector at a time, even if the app starts without an activity. */
    override fun watchHinge(changed: (Boolean) -> Unit): AutoCloseable {
        val subscription = Native.scope.launch(Dispatchers.Main.immediate) {
            val app = Native.context.applicationContext as Application
            var current: Activity? = null
            var observing: Job? = null

            fun stop(a: Activity) {
                if (current !== a) return
                observing?.cancel()
                observing = null
                current = null
            }

            fun attach(a: Activity) {
                if (a !== Native.activity || a === current || a.isDestroyed || a.isFinishing) return
                current?.let(::stop)
                current = a
                observing = launch {
                    WindowInfoTracker.getOrCreate(a).windowLayoutInfo(a)
                        .map { layout -> layout.displayFeatures.any { feature ->
                            feature is FoldingFeature && feature.isSeparating &&
                                feature.orientation == FoldingFeature.Orientation.VERTICAL &&
                                feature.state == FoldingFeature.State.HALF_OPENED
                        } }
                        .catch { emit(false) }
                        .distinctUntilChanged()
                        .collect { if (current === a) changed(it) }
                }
            }

            val callbacks = object : Application.ActivityLifecycleCallbacks {
                override fun onActivityResumed(activity: Activity) = attach(activity)
                override fun onActivityStopped(activity: Activity) = stop(activity)
                override fun onActivityDestroyed(activity: Activity) = stop(activity)
                override fun onActivityCreated(activity: Activity, state: Bundle?) = Unit
                override fun onActivityStarted(activity: Activity) = Unit
                override fun onActivityPaused(activity: Activity) = Unit
                override fun onActivitySaveInstanceState(activity: Activity, out: Bundle) = Unit
            }
            app.registerActivityLifecycleCallbacks(callbacks)
            try {
                Native.activity?.let(::attach)
                awaitCancellation()
            } finally {
                app.unregisterActivityLifecycleCallbacks(callbacks)
                current?.let(::stop)
            }
        }
        return NativeCloser { subscription.cancel() }
    }
}
