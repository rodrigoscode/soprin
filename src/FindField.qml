import QtQuick
import QtQuick.Controls

Rectangle {
    id: root

    property alias text: input.text
    property alias placeholder: hint.text
    readonly property bool typing: input.activeFocus

    function focusSearch() {
        input.forceActiveFocus()
        input.selectAll()
    }

    implicitHeight: 34
    implicitWidth: 240
    radius: Math.min(ui.radius, 17)
    color: ui.surface
    border.color: input.activeFocus ? ui.accent : ui.border
    Behavior on border.color { ColorAnimation { duration: 120 } }

    Glyph {
        id: lens
        anchors.left: parent.left
        anchors.leftMargin: 11
        anchors.verticalCenter: parent.verticalCenter
        name: "search"
        size: 15
        color: ui.faint
    }
    TextInput {
        id: input
        anchors.left: lens.right
        anchors.right: clear.left
        anchors.leftMargin: 8
        anchors.rightMargin: 4
        anchors.verticalCenter: parent.verticalCenter
        color: ui.text
        selectionColor: ui.accent
        selectedTextColor: ui.onAccent
        font.pixelSize: 13
        clip: true
        Keys.onEscapePressed: {
            text = ""
            focus = false
        }
        Label {
            id: hint
            anchors.fill: parent
            verticalAlignment: Text.AlignVCenter
            visible: input.text === ""
            color: ui.faint
            font.pixelSize: 13
            elide: Text.ElideRight
        }
    }
    IconButton {
        id: clear
        anchors.right: parent.right
        anchors.rightMargin: 3
        anchors.verticalCenter: parent.verticalCenter
        size: input.text === "" ? 0 : 26
        visible: input.text !== ""
        glyph: "close"
        onClicked: input.text = ""
    }
}
