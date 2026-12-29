import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

AbstractButton {
    id: root

    property string glyph
    property bool selected: false

    focusPolicy: Qt.NoFocus
    hoverEnabled: true
    implicitHeight: 28
    implicitWidth: row.implicitWidth + 20

    background: Rectangle {
        radius: 14
        color: root.selected ? Qt.rgba(ui.accent.r, ui.accent.g, ui.accent.b, ui.light ? 0.12 : 0.18) : root.down ? ui.border : root.hovered ? ui.raised : ui.surface
        border.color: root.selected || root.hovered ? Qt.rgba(ui.accent.r, ui.accent.g, ui.accent.b, 0.5) : ui.border
        Behavior on color { ColorAnimation { duration: 120 } }
    }
    contentItem: Item {
        RowLayout {
            id: row
            anchors.centerIn: parent
            spacing: 5
            Glyph { visible: root.glyph !== ""; name: root.glyph; size: 12; color: ui.accent }
            Label { text: root.text; font.pixelSize: 12; color: root.enabled ? ui.text : ui.faint }
        }
    }
}
