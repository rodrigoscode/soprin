import QtQuick

Item {
    id: root

    property real level: 0
    property color tone: ui.accent
    property int bars: 18

    implicitWidth: bars * 6
    implicitHeight: 28

    Row {
        anchors.centerIn: parent
        spacing: 2
        Repeater {
            model: root.bars
            delegate: Rectangle {
                required property int index
                readonly property real center: 1 - Math.abs(index - (root.bars - 1) / 2) / (root.bars / 2)
                readonly property real wave: 0.55 + 0.45 * Math.abs(Math.sin(index * 1.7))
                readonly property bool lit: index / root.bars < root.level * 1.15
                width: 4
                height: Math.max(4, root.height * Math.min(1, (0.18 + center * 0.82) * wave * (0.25 + root.level * 1.1)))
                anchors.verticalCenter: parent.verticalCenter
                radius: 2
                color: lit ? root.tone : Qt.rgba(root.tone.r, root.tone.g, root.tone.b, 0.22)
                Behavior on height { NumberAnimation { duration: 90 } }
                Behavior on color { ColorAnimation { duration: 90 } }
            }
        }
    }
}
