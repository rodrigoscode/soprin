import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

AbstractButton {
    id: root

    property string glyph
    property color tone: ui.accent

    checkable: false
    focusPolicy: Qt.NoFocus
    hoverEnabled: true
    implicitHeight: 34
    implicitWidth: row.implicitWidth + 26

    background: Rectangle {
        radius: 17
        color: root.checked ? Qt.rgba(root.tone.r, root.tone.g, root.tone.b, ui.light ? 0.10 : 0.14) : "transparent"
        border.color: root.checked ? Qt.rgba(root.tone.r, root.tone.g, root.tone.b, 0.45) : ui.border
        Behavior on color { ColorAnimation { duration: 140 } }
    }
    contentItem: Item {
        RowLayout {
            id: row
            anchors.centerIn: parent
            spacing: 7
            Glyph { name: root.glyph; size: 15; color: root.checked ? root.tone : ui.faint }
            Label {
                text: root.text
                font.pixelSize: 13
                color: root.checked ? ui.text : ui.faint
                font.strikeout: !root.checked
            }
        }
    }
}
