import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import "fmt.js" as Fmt

Item {
    id: root

    required property int index
    required property string kind
    required property string speaker
    required property string text
    required property real start
    required property bool question
    required property string agent
    property bool animate: true

    readonly property bool mine: speaker === "voce"
    readonly property string who: mine ? qsTr("You") : qsTr("Others")
    readonly property bool answer: kind === "answer"
    readonly property color tone: answer ? ui.success : mine ? ui.me : ui.others
    readonly property real maxBubble: Math.min(width * 0.76, 680)

    width: ListView.view ? ListView.view.width : 480
    implicitHeight: column.implicitHeight + 16

    opacity: animate ? 0 : 1
    transform: Translate { id: shift }
    Component.onCompleted: if (animate) appear.start()
    ParallelAnimation {
        id: appear
        NumberAnimation { target: root; property: "opacity"; to: 1; duration: 260 }
        NumberAnimation { target: shift; property: "y"; from: 12; to: 0; duration: 340; easing.type: Easing.OutCubic }
    }

    ColumnLayout {
        id: column
        spacing: 6
        width: Math.max(header.implicitWidth, bubble.Layout.preferredWidth)
        anchors.top: parent.top
        anchors.topMargin: 8
        anchors.left: root.mine ? undefined : parent.left
        anchors.right: root.mine ? parent.right : undefined
        anchors.leftMargin: 20
        anchors.rightMargin: 20

        RowLayout {
            id: header
            spacing: 8
            layoutDirection: root.mine ? Qt.RightToLeft : Qt.LeftToRight
            Layout.alignment: root.mine ? Qt.AlignRight : Qt.AlignLeft

            Rectangle {
                Layout.preferredWidth: 22
                Layout.preferredHeight: 22
                radius: 11
                gradient: Gradient {
                    GradientStop { position: 0; color: Qt.lighter(root.tone, 1.2) }
                    GradientStop { position: 1; color: root.tone }
                }
                Label {
                    anchors.centerIn: parent
                    visible: !root.answer
                    text: root.who.charAt(0)
                    color: ui.light ? "white" : ui.bg
                    font.pixelSize: 11
                    font.bold: true
                }
                Glyph {
                    anchors.centerIn: parent
                    visible: root.answer
                    name: "sparkles"
                    size: 13
                    stroke: 1.8
                    color: ui.light ? "white" : ui.bg
                }
            }
            Label {
                objectName: "speakerName"
                text: root.answer ? root.agent : root.who
                color: ui.text
                font.pixelSize: 13
                font.weight: Font.DemiBold
            }
            Label {
                text: Fmt.clock(root.start)
                color: ui.faint
                font.pixelSize: 12
                font.family: "monospace"
            }
            Rectangle {
                visible: root.question
                Layout.preferredHeight: 20
                Layout.preferredWidth: qRow.implicitWidth + 14
                radius: 10
                color: Qt.rgba(ui.warn.r, ui.warn.g, ui.warn.b, 0.16)
                Row {
                    id: qRow
                    anchors.centerIn: parent
                    spacing: 4
                    Glyph { name: "question"; size: 12; stroke: 2.2; color: ui.warn; anchors.verticalCenter: parent.verticalCenter }
                    Label { text: qsTr("Question"); color: ui.warn; font.pixelSize: 11; font.weight: Font.DemiBold }
                }
            }
        }

        Rectangle {
            id: bubble
            Layout.alignment: root.mine ? Qt.AlignRight : Qt.AlignLeft
            Layout.preferredWidth: Math.min(root.maxBubble, body.implicitWidth + 30)
            Layout.preferredHeight: body.implicitHeight + 22
            radius: Math.min(ui.radius * 1.5, 14)
            color: Qt.tint(ui.surface, Qt.rgba(root.tone.r, root.tone.g, root.tone.b, ui.light ? 0.08 : 0.10))
            border.width: root.question ? 1.5 : 1
            border.color: root.question ? ui.warn : Qt.rgba(root.tone.r, root.tone.g, root.tone.b, 0.28)

            Rectangle {
                visible: root.question
                anchors.fill: parent
                anchors.margins: -4
                radius: parent.radius + 4
                color: "transparent"
                border.color: Qt.rgba(ui.warn.r, ui.warn.g, ui.warn.b, 0.18)
                border.width: 3
            }

            Label {
                id: body
                anchors.fill: parent
                anchors.margins: 11
                anchors.leftMargin: 15
                anchors.rightMargin: 15
                text: root.text
                textFormat: Text.PlainText
                wrapMode: Text.Wrap
                color: ui.text
                font.pixelSize: 15
                lineHeight: 1.2
            }
        }
    }
}
