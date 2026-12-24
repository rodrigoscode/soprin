import QtQuick
import QtQuick.Controls

AbstractButton {
    id: root

    property string glyph
    property string tip
    property color tone: ui.muted
    property real size: 34

    implicitWidth: size
    implicitHeight: size
    focusPolicy: Qt.NoFocus
    hoverEnabled: true

    ToolTip.visible: hovered && tip !== ""
    ToolTip.text: tip
    ToolTip.delay: 400

    background: Rectangle {
        radius: Math.min(ui.radius, root.size / 2)
        color: root.down ? ui.border : root.hovered || root.checked ? ui.raised : "transparent"
        Behavior on color { ColorAnimation { duration: 120 } }
    }
    contentItem: Item {
        Glyph {
            anchors.centerIn: parent
            name: root.glyph
            size: root.size * 0.5
            color: root.checked ? ui.accent : root.hovered ? ui.text : root.tone
        }
    }
}
