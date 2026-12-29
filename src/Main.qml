import QtQuick
import QtQuick.Controls
import QtQuick.Controls.Material
import QtQuick.Layouts

ApplicationWindow {
    id: win

    width: 1200
    height: 780
    minimumWidth: 900
    minimumHeight: 580
    visible: true
    title: backend.recording ? qsTr("● Recording · %1").arg(backend.title) : "Soprin"
    color: ui.bg

    Material.theme: ui.light ? Material.Light : Material.Dark
    Material.accent: ui.accent
    Material.background: ui.bg
    Material.foreground: ui.text

    readonly property bool rightToLeft: Qt.application.layoutDirection === Qt.RightToLeft
    readonly property bool typing: activeFocusItem instanceof TextInput || activeFocusItem instanceof TextEdit
    property int page: 0
    readonly property bool focusMode: backend.recording && page === 0

    MiniWindow {}

    onActiveChanged: if (active) backend.refreshAgents()

    function go(index) {
        page = index
        if (index === 2)
            backend.refreshAgents()
        if (index === 1) {
            backend.refreshMeetings()
            backend.openLatest()
        }
    }
    function quit() {
        if (backend.recording)
            confirmQuit.open()
        else
            Qt.quit()
    }
    function cycleAppearance() {
        const modes = ["system", "light", "dark"]
        ui.mode = modes[(modes.indexOf(ui.mode) + 1) % modes.length]
    }

    Shortcut { sequence: "?"; enabled: !win.typing; onActivated: help.opened ? help.close() : help.open() }
    Shortcut { sequence: "F1"; onActivated: help.opened ? help.close() : help.open() }
    Shortcut { sequence: "Q"; enabled: !win.typing; onActivated: win.quit() }
    Shortcut { sequence: "Ctrl+Q"; onActivated: win.quit() }
    Shortcut {
        sequence: "Space"
        enabled: !win.typing
        onActivated: {
            win.go(0)
            livePage.toggle()
        }
    }
    Shortcut { sequence: "Ctrl+1"; onActivated: win.go(0) }
    Shortcut { sequence: "Ctrl+2"; onActivated: win.go(1) }
    Shortcut { sequence: "Ctrl+3"; onActivated: win.go(2) }
    Shortcut { sequence: "Ctrl+T"; onActivated: win.cycleAppearance() }
    Shortcut {
        sequence: "Ctrl+F"
        onActivated: {
            if (win.page === 2)
                win.go(1)
            if (win.page === 1)
                historyPage.searchInput.focusSearch()
            else if (backend.recording)
                livePage.searchInput.focusSearch()
        }
    }
    Shortcut {
        sequence: "A"
        enabled: !win.typing && backend.recording && backend.meetingAgent !== ""
        onActivated: backend.answer(0)
    }
    Shortcut {
        sequence: "Ctrl+K"
        enabled: backend.recording && backend.meetingAgent !== ""
        onActivated: {
            win.go(0)
            livePage.assistantPanel.focusAsk()
        }
    }
    Shortcut { sequence: "M"; enabled: !win.typing; onActivated: backend.toggleMini() }
    Shortcut {
        sequence: "S"
        enabled: !win.typing && backend.recording && backend.meetingAgent !== ""
        onActivated: {
            win.go(0)
            livePage.assistantPanel.tab = livePage.assistantPanel.tab === 1 ? 0 : 1
        }
    }
    Shortcut { sequence: "N"; enabled: !win.typing && win.page === 1; onActivated: historyPage.tab = 0 }
    Shortcut { sequence: "T"; enabled: !win.typing && win.page === 1; onActivated: historyPage.tab = 1 }
    Shortcut { sequence: "Ctrl+N"; enabled: !backend.recording; onActivated: { win.go(0); livePage.titleInput.forceActiveFocus() } }

    Item {
        anchors.fill: parent
        LayoutMirroring.enabled: win.rightToLeft
        LayoutMirroring.childrenInherit: true

        RowLayout {
            anchors.fill: parent
            spacing: 0

            Rectangle {
                objectName: "sidebar"
                Layout.preferredWidth: win.focusMode ? 68 : 244
                Behavior on Layout.preferredWidth { NumberAnimation { duration: 220; easing.type: Easing.OutCubic } }
                clip: true
                Layout.fillHeight: true
                color: ui.sidebar

                Rectangle {
                    anchors.right: parent.right
                    width: 1
                    height: parent.height
                    color: ui.border
                }

                ColumnLayout {
                    anchors.fill: parent
                    anchors.margins: 14
                    spacing: 4

                    RowLayout {
                        Layout.bottomMargin: 18
                        Layout.topMargin: 6
                        Layout.leftMargin: 4
                        spacing: 10
                        Rectangle {
                            Layout.preferredWidth: 34
                            Layout.preferredHeight: 34
                            radius: Math.min(ui.radius * 1.5, 10)
                            gradient: Gradient {
                                orientation: Gradient.Horizontal
                                GradientStop { position: 0; color: ui.me }
                                GradientStop { position: 1; color: ui.others }
                            }
                            Glyph { anchors.centerIn: parent; name: "live"; size: 18; stroke: 2.4; color: ui.light ? "white" : ui.bg }
                        }
                        ColumnLayout {
                            visible: !win.focusMode
                            spacing: 0
                            Label { text: "Soprin"; font.pixelSize: 15; font.weight: Font.Bold; color: ui.text }
                            Label { text: qsTr("Meeting assistant"); font.pixelSize: 11; color: ui.faint }
                        }
                    }

                    NavItem {
                        objectName: "navLive"
                        compact: win.focusMode
                        Layout.fillWidth: true
                        text: qsTr("Live")
                        glyph: "live"
                        keys: "Ctrl+1"
                        live: backend.recording
                        checked: win.page === 0
                        onClicked: win.go(0)
                    }
                    NavItem {
                        objectName: "navHistory"
                        compact: win.focusMode
                        Layout.fillWidth: true
                        text: qsTr("History")
                        glyph: "history"
                        keys: "Ctrl+2"
                        badge: backend.meetings.count > 0 ? backend.meetings.count.toLocaleString(Qt.locale(), 'f', 0) : ""
                        checked: win.page === 1
                        onClicked: win.go(1)
                    }
                    NavItem {
                        objectName: "navSettings"
                        compact: win.focusMode
                        Layout.fillWidth: true
                        text: qsTr("Settings")
                        glyph: "sliders"
                        keys: "Ctrl+3"
                        checked: win.page === 2
                        onClicked: win.go(2)
                    }

                    NavItem {
                        objectName: "navMini"
                        compact: win.focusMode
                        Layout.fillWidth: true
                        text: qsTr("Compact window")
                        glyph: "mini"
                        keys: "M"
                        checked: backend.mini
                        onClicked: backend.toggleMini()
                    }

                    Label {
                        Layout.topMargin: 22
                        Layout.leftMargin: 10
                        Layout.bottomMargin: 4
                        visible: recent.count > 0 && !win.focusMode
                        text: qsTr("RECENT")
                        font.pixelSize: 11
                        font.weight: Font.Bold
                        font.letterSpacing: 1.2
                        color: ui.faint
                    }
                    Repeater {
                        id: recent
                        model: backend.meetings
                        delegate: AbstractButton {
                            id: entry
                            required property int index
                            required property string dir
                            required property string title
                            visible: index < 5 && !win.focusMode
                            Layout.fillWidth: true
                            implicitHeight: visible ? 32 : 0
                            hoverEnabled: true
                            focusPolicy: Qt.NoFocus
                            onClicked: {
                                win.go(1)
                                backend.openMeeting(dir)
                            }
                            background: Rectangle {
                                radius: Math.min(ui.radius, 8)
                                color: entry.hovered ? ui.raised : "transparent"
                            }
                            contentItem: RowLayout {
                                spacing: 10
                                Rectangle {
                                    Layout.leftMargin: 12
                                    Layout.preferredWidth: 6
                                    Layout.preferredHeight: 6
                                    radius: 3
                                    color: backend.historyDir === entry.dir ? ui.accent : ui.faint
                                }
                                Label {
                                    Layout.fillWidth: true
                                    Layout.rightMargin: 8
                                    text: entry.title
                                    elide: Text.ElideRight
                                    font.pixelSize: 13
                                    color: entry.hovered ? ui.text : ui.muted
                                }
                            }
                        }
                    }

                    Item { Layout.fillHeight: true }

                    Rectangle {
                        Layout.fillWidth: true
                        Layout.preferredHeight: 40
                        radius: Math.min(ui.radius, 10)
                        color: ui.surface
                        border.color: ui.border
                        RowLayout {
                            anchors.fill: parent
                            anchors.leftMargin: 12
                            anchors.rightMargin: 6
                            spacing: 8
                            Rectangle {
                                Layout.preferredWidth: 8
                                Layout.preferredHeight: 8
                                radius: 4
                                color: backend.connected ? ui.success : ui.danger
                            }
                            Label {
                                objectName: "connection"
                                visible: !win.focusMode
                                Layout.fillWidth: true
                                text: backend.connected ? qsTr("Recorder ready") : qsTr("Recorder offline")
                                font.pixelSize: 12
                                color: ui.muted
                                elide: Text.ElideRight
                            }
                            IconButton { visible: !win.focusMode; glyph: "keyboard"; size: 28; tip: qsTr("Shortcuts (?)"); onClicked: help.open() }
                        }
                    }

                    Rectangle {
                        visible: !win.focusMode
                        Layout.fillWidth: true
                        Layout.topMargin: 6
                        Layout.preferredHeight: 38
                        radius: Math.min(ui.radius, 10)
                        color: ui.surface
                        border.color: ui.border
                        RowLayout {
                            anchors.fill: parent
                            anchors.margins: 3
                            spacing: 2
                            Repeater {
                                model: [
                                    { mode: "light", glyph: "sun", tip: qsTr("Light") },
                                    { mode: "system", glyph: "monitor", tip: qsTr("Omarchy theme") },
                                    { mode: "dark", glyph: "moon", tip: qsTr("Dark") }
                                ]
                                delegate: AbstractButton {
                                    id: seg
                                    required property var modelData
                                    readonly property bool selected: ui.mode === modelData.mode
                                    Layout.fillWidth: true
                                    Layout.fillHeight: true
                                    hoverEnabled: true
                                    focusPolicy: Qt.NoFocus
                                    ToolTip.visible: hovered
                                    ToolTip.text: modelData.tip
                                    ToolTip.delay: 400
                                    onClicked: ui.mode = modelData.mode
                                    background: Rectangle {
                                        radius: Math.min(ui.radius, 8)
                                        color: seg.selected ? ui.raised : "transparent"
                                        border.color: seg.selected ? ui.border : "transparent"
                                        Behavior on color { ColorAnimation { duration: 140 } }
                                    }
                                    contentItem: Item {
                                        Glyph {
                                            anchors.centerIn: parent
                                            name: seg.modelData.glyph
                                            size: 16
                                            color: seg.selected ? ui.accent : ui.faint
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }

            StackLayout {
                Layout.fillWidth: true
                Layout.fillHeight: true
                currentIndex: win.page
                LivePage { id: livePage }
                HistoryPage { id: historyPage }
                SettingsPage {}
            }
        }

        Rectangle {
            id: toast
            objectName: "toast"
            anchors.horizontalCenter: parent.horizontalCenter
            anchors.horizontalCenterOffset: 122
            anchors.bottom: parent.bottom
            anchors.bottomMargin: backend.error !== "" ? 24 : -height
            Behavior on anchors.bottomMargin { NumberAnimation { duration: 220; easing.type: Easing.OutCubic } }
            width: Math.min(toastRow.implicitWidth + 32, parent.width - 300)
            height: 48
            radius: Math.min(ui.radius * 1.5, 12)
            color: ui.raised
            border.color: ui.danger
            RowLayout {
                id: toastRow
                anchors.fill: parent
                anchors.leftMargin: 16
                anchors.rightMargin: 8
                spacing: 10
                Rectangle { Layout.preferredWidth: 8; Layout.preferredHeight: 8; radius: 4; color: ui.danger }
                Label {
                    Layout.fillWidth: true
                    text: backend.error
                    elide: Text.ElideRight
                    color: ui.text
                }
                IconButton { glyph: "close"; size: 30; onClicked: backend.dismissError() }
            }
            Timer {
                running: backend.error !== ""
                interval: 8000
                onTriggered: backend.dismissError()
            }
        }
    }

    Popup {
        id: help
        objectName: "help"
        anchors.centerIn: Overlay.overlay
        modal: true
        focus: true
        padding: 28
        Overlay.modal: Rectangle { color: Qt.rgba(0, 0, 0, ui.light ? 0.25 : 0.5) }
        background: Rectangle {
            color: ui.surface
            border.color: ui.border
            radius: Math.min(ui.radius * 1.5, 16)
        }

        ColumnLayout {
            spacing: 10
            LayoutMirroring.enabled: win.rightToLeft
            LayoutMirroring.childrenInherit: true

            Label { text: qsTr("Keyboard shortcuts"); font.pixelSize: 18; font.weight: Font.DemiBold; color: ui.text; Layout.bottomMargin: 6 }
            Repeater {
                model: [
                    { keys: "Space", action: qsTr("Start or stop recording") },
                    { keys: "Ctrl+N", action: qsTr("Name the next meeting") },
                    { keys: "A", action: qsTr("Answer the latest question") },
                    { keys: "Ctrl+K", action: qsTr("Ask the assistant") },
                    { keys: "S", action: qsTr("Answers or summary so far") },
                    { keys: "M", action: qsTr("Show or hide the compact window") },
                    { keys: "N / T", action: qsTr("Notes or transcript, in the history") },
                    { keys: "Ctrl+1 / 2 / 3", action: qsTr("Live, history, settings") },
                    { keys: "Ctrl+F", action: qsTr("Search") },
                    { keys: "Ctrl+T", action: qsTr("Switch between Omarchy, light and dark") },
                    { keys: "? / F1", action: qsTr("Show or hide the shortcuts") },
                    { keys: "Q", action: qsTr("Quit") }
                ]
                delegate: RowLayout {
                    required property var modelData
                    spacing: 20
                    Rectangle {
                        Layout.preferredWidth: 128
                        Layout.preferredHeight: 26
                        radius: Math.min(ui.radius, 6)
                        color: ui.raised
                        border.color: ui.border
                        Label {
                            anchors.centerIn: parent
                            text: modelData.keys
                            color: ui.accent
                            font.family: "monospace"
                            font.pixelSize: 12
                        }
                    }
                    Label { text: modelData.action; color: ui.text }
                }
            }
        }
    }

    Dialog {
        id: confirmQuit
        objectName: "confirmQuit"
        anchors.centerIn: Overlay.overlay
        modal: true
        focus: true
        title: qsTr("Stop recording and quit?")
        Overlay.modal: Rectangle { color: Qt.rgba(0, 0, 0, ui.light ? 0.25 : 0.5) }
        width: Math.min(460, win.width - 80)
        Material.roundedScale: ui.radius
        contentItem: Label {
            LayoutMirroring.enabled: win.rightToLeft
            text: qsTr("The meeting so far is saved. Recording stops when the app closes.")
            wrapMode: Text.Wrap
            color: ui.muted
        }
        footer: DialogButtonBox {
            LayoutMirroring.enabled: win.rightToLeft
            LayoutMirroring.childrenInherit: true
            Button {
                text: qsTr("Keep recording")
                flat: true
                DialogButtonBox.buttonRole: DialogButtonBox.RejectRole
            }
            Button {
                text: qsTr("Stop and quit")
                flat: true
                Material.foreground: ui.danger
                DialogButtonBox.buttonRole: DialogButtonBox.AcceptRole
            }
        }
        onAccepted: Qt.quit()
    }
}
