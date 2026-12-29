import QtQuick
import "fmt.js" as Fmt

Item {
    id: root

    property var model
    property real duration: 1
    signal picked(int row)

    implicitHeight: 34

    Rectangle {
        anchors.verticalCenter: parent.verticalCenter
        width: parent.width
        height: 14
        radius: 4
        color: ui.surface
        border.color: ui.border
    }
    Repeater {
        model: root.model
        delegate: Item {
            id: seg
            required property int index
            required property string kind
            required property string speaker
            required property real start
            required property real end
            required property bool question
            required property int personIndex
            readonly property real span: Math.max(root.duration, 1)
            visible: kind === "utterance"
            x: root.width * Math.min(start, span) / span
            width: Math.max(2, root.width * Math.max(0, end - start) / span)
            height: root.height

            Rectangle {
                anchors.verticalCenter: parent.verticalCenter
                width: parent.width
                height: seg.speaker === "voce" ? 6 : 10
                radius: 2
                color: seg.speaker === "voce" ? ui.me : Fmt.personTone(ui.others, seg.personIndex)
                opacity: hover.hovered ? 1 : 0.75
            }
            Rectangle {
                visible: seg.question
                anchors.horizontalCenter: parent.horizontalCenter
                anchors.top: parent.top
                width: 8
                height: 8
                radius: 4
                color: ui.warn
                border.color: ui.bg
            }
            HoverHandler { id: hover; cursorShape: Qt.PointingHandCursor }
            TapHandler { onTapped: root.picked(seg.index) }
        }
    }
}
