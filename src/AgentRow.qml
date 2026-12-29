import QtQuick
import QtQuick.Controls
import QtQuick.Controls.Material
import QtQuick.Layouts

RowLayout {
    id: row

    required property var modelData
    readonly property bool installed: modelData.installed
    readonly property bool signedIn: modelData.logged_in
    readonly property bool waiting: backend.waitingFor === modelData.name

    Layout.fillWidth: true
    spacing: 14

    function speedName(speed: string): string {
        return speed === "fast" ? qsTr("fast") : speed === "balanced" ? qsTr("balanced") : qsTr("slow")
    }

    Rectangle {
        Layout.preferredWidth: 38
        Layout.preferredHeight: 38
        radius: 19
        color: row.signedIn ? Qt.rgba(ui.accent.r, ui.accent.g, ui.accent.b, 0.16) : ui.raised
        border.color: row.signedIn ? Qt.rgba(ui.accent.r, ui.accent.g, ui.accent.b, 0.4) : ui.border
        Label {
            anchors.centerIn: parent
            text: row.modelData.label.charAt(0)
            color: row.signedIn ? ui.accent : ui.faint
            font.pixelSize: 16
            font.weight: Font.Bold
        }
    }

    ColumnLayout {
        Layout.fillWidth: true
        spacing: 2
        RowLayout {
            spacing: 8
            Label { text: row.modelData.label; color: ui.text; font.pixelSize: 14 }
            Rectangle {
                Layout.preferredWidth: 8
                Layout.preferredHeight: 8
                radius: 4
                color: row.signedIn ? ui.success : row.installed ? ui.warn : ui.faint
            }
            Label {
                objectName: "agentState-" + row.modelData.name
                text: row.waiting ? qsTr("Waiting for the terminal…") : row.signedIn ? qsTr("Signed in") : row.installed ? qsTr("Signed out") : qsTr("Not installed")
                color: ui.muted
                font.pixelSize: 12
            }
        }
        Label {
            Layout.fillWidth: true
            visible: text !== ""
            wrapMode: Text.Wrap
            text: row.modelData.error ? row.modelData.error
                : row.signedIn ? (row.modelData.detail || "")
                : row.installed ? qsTr("Sign in once in the terminal; soprin reuses the CLI's own login.")
                : row.modelData.installable ? qsTr("Install its command-line tool, then sign in.")
                : qsTr("Install its command-line tool from the official site, then sign in.")
            color: row.modelData.error ? ui.danger : ui.faint
            font.pixelSize: 12
        }
    }

    ComboBox {
        id: modelBox
        objectName: "agentModel-" + row.modelData.name
        readonly property var options: (row.modelData.models || []).map(m => ({
            id: m.id,
            text: m.label + " · " + row.speedName(m.speed) + (m.recommended ? " ★" : "")
        }))
        visible: row.signedIn && options.length > 0
        Layout.preferredWidth: 230
        textRole: "text"
        valueRole: "id"
        model: options
        currentIndex: Math.max(0, options.findIndex(o => o.id === backend.agentModels[row.modelData.name]))
        onActivated: backend.setAgentModel(row.modelData.name, currentValue)
        focusPolicy: Qt.NoFocus
        Material.roundedScale: ui.radius
        ToolTip.visible: hovered
        ToolTip.delay: 400
        ToolTip.text: qsTr("Model for the answers. ★ is the fastest one that still answers well in real time.")
    }

    BusyIndicator {
        visible: row.waiting
        running: visible
        Layout.preferredWidth: 28
        Layout.preferredHeight: 28
    }

    Button {
        objectName: "agentAction-" + row.modelData.name
        visible: row.installed ? (!row.signedIn || row.modelData.can_logout) : row.modelData.installable
        enabled: backend.waitingFor === ""
        text: !row.installed ? qsTr("Install") : row.signedIn ? qsTr("Sign out") : qsTr("Sign in")
        flat: row.signedIn
        focusPolicy: Qt.NoFocus
        Material.roundedScale: ui.radius
        Material.foreground: row.signedIn ? ui.muted : ui.accent
        onClicked: {
            if (!row.installed)
                backend.installAgent(row.modelData.name)
            else if (row.signedIn)
                backend.logoutAgent(row.modelData.name)
            else
                backend.loginAgent(row.modelData.name)
        }
    }

    RadioButton {
        objectName: "agentUse-" + row.modelData.name
        enabled: row.signedIn
        checked: backend.agent === row.modelData.name
        focusPolicy: Qt.NoFocus
        onClicked: backend.agent = row.modelData.name
        ToolTip.visible: hovered
        ToolTip.delay: 400
        ToolTip.text: qsTr("Use in the next recordings")
    }
}
