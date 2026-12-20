# Architecture

Shared MyGo components for desktop and mobile apps. Applications supply copy, actions, palette choices and platform integration. Mount signals in the owning window and stop subscriptions at unmount. Post worker results to the main thread.

## Window and input ownership

`DesktopShell` keeps page content separate from navigation. Hosts supply their static groups or draggable items and bottom controls. Caption buttons share native maximize hit testing, including over scrims. Flyouts allocate their own signals. Each unmount removes only that subscription. A second primary click within 250 ms focuses the main window. Secondary clicks cancel pending callbacks before the menu opens. The host supplies icon bytes and operating system marks.

`FormDialog` keeps edits when the backdrop is clicked. Escape and explicit close actions go through the host. Settings sheets can dismiss from the backdrop. Search matches all query terms, ranks title matches first and highlights a selected row for two seconds. Toast timers, text debouncing and scroll positions belong to their mounted window.

`Rows.Content` accepts an avatar, a title with an interactive explanation, and a control. Set `Dividers` for lists where siblings appear or disappear independently. The layout then separates the visible rows. `RunModeSection` accepts an optional `Help` control for each choice. `TourShell` can make the gap between the step indicator and the language control draggable without taking input from either control.

## Adaptive controls

Use `forms.CenteredColumn` inside an existing vertical scroll view or column. The content fills the space inside the parent's padding up to the supplied width. Any extra space is split equally between the two sides. The host keeps its scroll state, spacing and the alignment of controls inside the column. `forms.PageColumn` provides a settings scroll view around the same column. Both use a 720 point limit when the supplied width is zero or negative.

The host can provide a reactive leading inset when it hides the sidebar. `PanelChrome` supplies a flyout's background and border without changing the host's internal spacing. A `Destination` can mount a live badge within its tab. The host supplies the label, glyph and badge content, and can supply the island outline color.

Desktop labels must reach 4.5 to 1 on both the window base and the pane. A status dot may retain its stronger brand color. `MaterialPalette.Resolve` preserves valid device colors, selects a readable foreground for a partial accent pair and falls back to the static neutral family when the system surface ladder cannot support both text roles.

The navigation island leaves 12 dp above the bottom safe inset. Hosts with an already inset viewport pass zero. A side rail can move to either edge. Account for the keyboard independently when reserving space for scrolling. A `ScrollRegistry` creates a MyGo scroll state for each page key. Keep the registry in its window and use a distinct key per detail record.

`BackRouter.FollowStack` mirrors the host's ordered screen paths in one window-owned MyGo router. A gesture previews the preceding page. A cancelled gesture leaves host state unchanged. An open sheet or dialog handles Back before a page can leave. A committed gesture removes one page even when the host updates its signals synchronously. Clearing the list returns to the root, where the system handles Back. Do not install unconditional Back or Escape handlers alongside the router.

`mobile/androidstyle` reads the system tones on Android 12 and later, without wallpaper access. Hosts select their own static scheme for older releases or missing colors. A primary color used for text must remain legible on all six surfaces as well as providing a readable filled button. Jetpack Window reports vertical half-open hinges while an activity is visible. Closing the window releases the subscription. An unavailable or flat hinge leaves the size-based rule in effect.
