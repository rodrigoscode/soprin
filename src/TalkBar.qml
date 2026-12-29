import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import "fmt.js" as Fmt

RowLayout {
    id: root

    property real me: 0
    property real others: 0
    property int words: 0
    property real barWidth: 140
    property bool showPace: true
    property var people: []
    readonly property real total: me + others
    readonly property real share: total > 0 ? me / total : 0.5
    readonly property int wpm: me > 20 ? Math.round(words / (me / 60)) : 0

    spacing: 8
    opacity: total > 0 ? 1 : 0.5

    Label {
        objectName: "talkMe"
        text: qsTr("You %1%").arg(Math.round(root.share * 100))
        color: ui.me
        font.pixelSize: 12
        font.weight: Font.DemiBold
    }
    Rectangle {
        Layout.preferredWidth: root.barWidth
        Layout.preferredHeight: 8
        radius: 4
        color: root.total > 0 ? ui.others : ui.border
        Rectangle {
            width: parent.width * root.share
            height: parent.height
            radius: 4
            color: root.total > 0 ? ui.me : ui.border
            Behavior on width { NumberAnimation { duration: 300; easing.type: Easing.OutCubic } }
        }
        Row {
            objectName: "talkPeople"
            anchors.right: parent.right
            height: parent.height
            Repeater {
                model: root.total > 0 ? root.people : []
                delegate: Rectangle {
                    required property var modelData
                    width: parent.parent.width * modelData.seconds / root.total
                    height: parent.height
                    color: Fmt.personTone(ui.others, modelData.index)
                }
            }
        }
    }
    Label {
        text: qsTr("%1% Others").arg(Math.round((1 - root.share) * 100))
        color: ui.others
        font.pixelSize: 12
        font.weight: Font.DemiBold
    }
    Label {
        objectName: "talkPace"
        visible: root.showPace && root.wpm > 0
        Layout.leftMargin: 4
        text: qsTr("%1 words/min").arg(root.wpm)
        color: ui.faint
        font.pixelSize: 12
        ToolTip.visible: paceHover.hovered
        ToolTip.text: qsTr("Your pace. Around 130 to 160 is easy to follow.")
        HoverHandler { id: paceHover }
    }
}
