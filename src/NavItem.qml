import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

AbstractButton {
    id: root

    property string glyph
    property string badge
    property bool live: false
    property string keys
    property bool compact: false

    implicitHeight: 40
    focusPolicy: Qt.NoFocus
    hoverEnabled: true
    ToolTip.visible: compact && hovered
    ToolTip.text: text
    ToolTip.delay: 300

    background: Rectangle {
        radius: Math.min(ui.radius, 10)
        color: root.checked ? Qt.rgba(ui.accent.r, ui.accent.g, ui.accent.b, ui.light ? 0.12 : 0.16)
                            : root.hovered ? ui.raised : "transparent"
        Behavior on color { ColorAnimation { duration: 140 } }

        Rectangle {
            width: 3
            height: root.checked ? 18 : 0
            radius: 2
            anchors.left: parent.left
            anchors.verticalCenter: parent.verticalCenter
            color: ui.accent
            Behavior on height { NumberAnimation { duration: 180; easing.type: Easing.OutCubic } }
        }
    }

    contentItem: RowLayout {
        spacing: 12
        Item { Layout.preferredWidth: 2 }
        Glyph {
            name: root.glyph
            size: 18
            color: root.checked ? ui.accent : ui.muted
        }
        Label {
            visible: !root.compact
            Layout.fillWidth: true
            text: root.text
            elide: Text.ElideRight
            color: root.checked ? ui.text : ui.muted
            font.pixelSize: 14
            font.weight: root.checked ? Font.DemiBold : Font.Normal
        }
        Rectangle {
            visible: root.live
            Layout.preferredWidth: 8
            Layout.preferredHeight: 8
            radius: 4
            color: ui.danger
            SequentialAnimation on opacity {
                running: root.live
                loops: Animation.Infinite
                NumberAnimation { to: 0.25; duration: 700; easing.type: Easing.InOutSine }
                NumberAnimation { to: 1; duration: 700; easing.type: Easing.InOutSine }
            }
        }
        Label {
            visible: root.badge !== "" && !root.live && !root.compact
            text: root.badge
            color: ui.faint
            font.pixelSize: 12
        }
        Label {
            visible: root.keys !== "" && root.hovered && !root.live && !root.compact
            text: root.keys
            color: ui.faint
            font.pixelSize: 11
            font.family: "monospace"
        }
        Item { Layout.preferredWidth: 4 }
    }
}
