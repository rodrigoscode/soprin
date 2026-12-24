import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

AbstractButton {
    id: root

    readonly property bool active: backend.agent !== "nenhum"

    objectName: "agentPicker"
    focusPolicy: Qt.NoFocus
    hoverEnabled: true
    implicitHeight: 34
    implicitWidth: row.implicitWidth + 26
    onClicked: menu.open()

    background: Rectangle {
        radius: 17
        color: root.active ? Qt.rgba(ui.accent.r, ui.accent.g, ui.accent.b, ui.light ? 0.10 : 0.14) : root.hovered ? ui.raised : "transparent"
        border.color: root.active ? Qt.rgba(ui.accent.r, ui.accent.g, ui.accent.b, 0.45) : ui.border
    }
    contentItem: Item {
        RowLayout {
            id: row
            anchors.centerIn: parent
            spacing: 7
            Glyph { name: "sparkles"; size: 15; color: root.active ? ui.accent : ui.faint }
            Label {
                text: root.active ? qsTr("Assistant: %1").arg(backend.agentLabel(backend.agent)) : qsTr("No assistant")
                font.pixelSize: 13
                color: root.active ? ui.text : ui.faint
            }
            Glyph { name: "chevron"; size: 13; color: ui.faint }
        }
    }

    Menu {
        id: menu
        objectName: "agentMenu"
        y: root.height + 6

        MenuItem {
            text: qsTr("No assistant")
            checkable: true
            checked: !root.active
            onTriggered: backend.agent = "nenhum"
        }
        Instantiator {
            model: backend.agents
            delegate: MenuItem {
                required property var modelData
                objectName: "pick-" + modelData.name
                text: modelData.logged_in ? modelData.label : qsTr("%1 (sign in under Settings)").arg(modelData.label)
                enabled: modelData.logged_in
                checkable: true
                checked: backend.agent === modelData.name
                onTriggered: backend.agent = modelData.name
            }
            onObjectAdded: (index, object) => menu.insertItem(index + 1, object)
            onObjectRemoved: (index, object) => menu.removeItem(object)
        }
        MenuSeparator {}
        MenuItem {
            text: qsTr("Manage agents…")
            onTriggered: win.go(2)
        }
    }
}
