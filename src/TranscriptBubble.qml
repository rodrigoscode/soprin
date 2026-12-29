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
    required property int questionId
    required property string person
    required property string name
    required property int personIndex
    property bool animate: true
    property bool highlighted: false
    readonly property bool continues: ListView.view !== null && ListView.previousSection === ListView.section && index > 0
    signal questionClicked(int questionId)
    signal renameRequested(string person, string name, int number)

    readonly property bool mine: speaker === "voce"
    readonly property string who: person !== "" ? (name !== "" ? name : qsTr("Person %1").arg(person.slice(1))) : mine ? qsTr("You") : qsTr("Others")
    readonly property bool answer: kind === "answer"
    readonly property bool partial: kind === "partial"
    readonly property color tone: answer ? ui.success : mine ? ui.me : Fmt.personTone(ui.others, personIndex)
    readonly property real maxBubble: Math.min(width - 140, 720)

    width: ListView.view ? ListView.view.width : 480
    implicitHeight: column.implicitHeight + (continues ? 4 : 14)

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
        spacing: 4
        anchors.top: parent.top
        anchors.topMargin: root.continues ? 2 : 12
        anchors.left: parent.left
        anchors.right: parent.right
        anchors.leftMargin: 20
        anchors.rightMargin: 20

        RowLayout {
            id: header
            visible: !root.continues
            spacing: 8
            Glyph {
                visible: root.answer
                name: "sparkles"
                size: 13
                stroke: 1.8
                color: root.tone
            }
            Label {
                objectName: "speakerName"
                text: root.answer ? root.agent : root.who
                color: root.tone
                font.pixelSize: 13
                font.weight: Font.DemiBold
                HoverHandler { enabled: root.person !== ""; cursorShape: Qt.PointingHandCursor }
                TapHandler { enabled: root.person !== ""; onTapped: root.renameRequested(root.person, root.name, parseInt(root.person.slice(1))) }
            }
            Label {
                text: Fmt.clock(root.start)
                color: ui.faint
                font.pixelSize: 12
                font.features: { "tnum": 1 }
            }
        }

        RowLayout {
            spacing: 8
            Rectangle {
                id: bubble
                Layout.preferredWidth: Math.min(root.maxBubble, body.implicitWidth + 26)
                Layout.preferredHeight: body.implicitHeight + 18
                radius: Math.min(ui.radius * 1.5, 12)
                color: Qt.tint(ui.surface, Qt.rgba(root.tone.r, root.tone.g, root.tone.b, root.partial ? 0.05 : ui.light ? 0.10 : 0.13))
                border.width: root.highlighted ? 1.5 : root.partial ? 1 : 0
                border.color: root.highlighted ? ui.warn : Qt.rgba(root.tone.r, root.tone.g, root.tone.b, 0.30)
                Behavior on border.color { ColorAnimation { duration: 200 } }

                Rectangle {
                    objectName: "questionMark"
                    visible: root.question
                    anchors.left: parent.left
                    anchors.top: parent.top
                    anchors.bottom: parent.bottom
                    anchors.margins: 6
                    width: 3
                    radius: 1.5
                    color: ui.warn
                }
                HoverHandler { enabled: root.question; cursorShape: Qt.PointingHandCursor }
                TapHandler { enabled: root.question; onTapped: root.questionClicked(root.questionId) }

                Label {
                    id: body
                    anchors.fill: parent
                    anchors.margins: 9
                    anchors.leftMargin: 13
                    anchors.rightMargin: 13
                    text: root.text
                    textFormat: Text.PlainText
                    wrapMode: Text.Wrap
                    color: root.partial ? Qt.rgba(ui.text.r, ui.text.g, ui.text.b, 0.66) : ui.text
                    font.pixelSize: 15
                    lineHeight: 1.25
                }
            }
            Rectangle {
                objectName: "questionTag"
                visible: root.question
                Layout.alignment: Qt.AlignVCenter
                Layout.preferredHeight: 22
                Layout.preferredWidth: qRow.implicitWidth + 14
                radius: 11
                color: Qt.rgba(ui.warn.r, ui.warn.g, ui.warn.b, 0.16)
                HoverHandler { cursorShape: Qt.PointingHandCursor }
                TapHandler { onTapped: root.questionClicked(root.questionId) }
                Row {
                    id: qRow
                    anchors.centerIn: parent
                    spacing: 4
                    Glyph { name: "question"; size: 12; stroke: 2.2; color: ui.warn; anchors.verticalCenter: parent.verticalCenter }
                    Label { text: qsTr("Question"); color: ui.warn; font.pixelSize: 11; font.weight: Font.DemiBold }
                }
            }
        }
    }
}
