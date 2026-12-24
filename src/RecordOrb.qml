import QtQuick
import QtQuick.Controls

AbstractButton {
    id: root

    property bool recording: false
    property bool busy: false
    property real level: 0
    readonly property color tone: recording ? ui.danger : ui.accent

    implicitWidth: 176
    implicitHeight: 176
    focusPolicy: Qt.NoFocus
    hoverEnabled: true

    background: Item {
        Repeater {
            model: 3
            delegate: Rectangle {
                id: ring
                required property int index
                anchors.centerIn: parent
                width: root.width * 0.62
                height: width
                radius: width / 2
                color: "transparent"
                border.color: root.tone
                border.width: 2
                opacity: 0
                SequentialAnimation {
                    running: root.visible && !root.busy
                    loops: Animation.Infinite
                    PauseAnimation { duration: ring.index * 900 }
                    ParallelAnimation {
                        NumberAnimation { target: ring; property: "scale"; from: 1; to: 1.6; duration: 2700; easing.type: Easing.OutCubic }
                        NumberAnimation { target: ring; property: "opacity"; from: 0.45; to: 0; duration: 2700; easing.type: Easing.OutCubic }
                    }
                }
            }
        }
        Rectangle {
            anchors.centerIn: parent
            width: root.width * 0.74
            height: width
            radius: width / 2
            color: Qt.rgba(root.tone.r, root.tone.g, root.tone.b, 0.10 + root.level * 0.25)
            scale: 1 + root.level * 0.12
            Behavior on scale { NumberAnimation { duration: 120 } }
        }
        Rectangle {
            id: core
            anchors.centerIn: parent
            width: root.width * 0.6
            height: width
            radius: width / 2
            scale: root.down ? 0.95 : root.hovered ? 1.04 : 1
            Behavior on scale { NumberAnimation { duration: 160; easing.type: Easing.OutBack } }
            gradient: Gradient {
                GradientStop { position: 0; color: Qt.lighter(root.tone, 1.18) }
                GradientStop { position: 1; color: Qt.darker(root.tone, 1.12) }
            }
            border.color: Qt.lighter(root.tone, 1.35)
            border.width: 1
        }
    }

    contentItem: Item {
        Glyph {
            anchors.centerIn: parent
            visible: !root.recording
            name: "mic"
            size: root.width * 0.2
            stroke: 2.2
            color: ui.onAccent
        }
        Rectangle {
            anchors.centerIn: parent
            visible: root.recording
            width: root.width * 0.16
            height: width
            radius: Math.min(6, ui.radius)
            color: "white"
        }
        BusyIndicator {
            anchors.centerIn: parent
            visible: root.busy
            running: root.busy
        }
    }
}
