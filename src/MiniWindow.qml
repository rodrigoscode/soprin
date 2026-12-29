import QtQuick
import QtQuick.Controls
import QtQuick.Controls.Material
import QtQuick.Layouts
import "fmt.js" as Fmt

Window {
    id: mini

    objectName: "miniWindow"
    title: "Soprin mini"
    width: 420
    height: 260
    minimumWidth: 320
    minimumHeight: 180
    visible: backend.mini
    flags: Qt.Tool | Qt.WindowStaysOnTopHint
    color: ui.bg
    onClosing: backend.mini = false

    Material.theme: ui.light ? Material.Light : Material.Dark
    Material.accent: ui.accent

    readonly property var latest: latestCard.item
    Instantiator {
        id: latestCard
        model: backend.assistant
        property var item: null
        delegate: QtObject {
            required property int index
            required property string question
            required property string html
            required property string phase
            required property string error
        }
        onObjectAdded: (index, object) => {
            if (index === 0)
                item = object
        }
        onObjectRemoved: (index, object) => {
            if (object === item)
                item = count > 0 ? objectAt(0) : null
        }
    }

    ColumnLayout {
        anchors.fill: parent
        focus: true
        Keys.onEscapePressed: backend.mini = false
        Keys.onPressed: (event) => {
            if (event.key === Qt.Key_A && backend.recording && backend.meetingAgent !== "") {
                backend.answer(0)
                event.accepted = true
            }
        }
        anchors.margins: 14
        spacing: 10

        RowLayout {
            Layout.fillWidth: true
            spacing: 8
            Rectangle {
                Layout.preferredWidth: 8
                Layout.preferredHeight: 8
                radius: 4
                color: backend.recording ? ui.danger : ui.faint
            }
            Label {
                objectName: "miniTimer"
                text: backend.recording ? Fmt.clock(backend.elapsed) : qsTr("Not recording")
                color: ui.text
                font.family: "monospace"
                font.pixelSize: 13
            }
            Label {
                Layout.fillWidth: true
                text: backend.title
                elide: Text.ElideRight
                color: ui.muted
                font.pixelSize: 12
            }
            LevelMeter { level: backend.othersLevel; tone: ui.others; bars: 8; implicitHeight: 18 }
            LevelMeter { level: backend.meLevel; tone: ui.me; bars: 8; implicitHeight: 18 }
            IconButton { glyph: "close"; size: 26; tip: qsTr("Close (Esc)"); onClicked: backend.mini = false }
        }

        Rectangle {
            Layout.fillWidth: true
            Layout.fillHeight: true
            radius: Math.min(ui.radius * 1.5, 12)
            color: ui.surface
            border.color: mini.latest && mini.latest.phase === "thinking" ? ui.accent : ui.border
            clip: true

            Flickable {
                anchors.fill: parent
                anchors.margins: 14
                contentHeight: content.implicitHeight
                clip: true
                boundsBehavior: Flickable.StopAtBounds
                ColumnLayout {
                    id: content
                    width: parent.width
                    spacing: 8
                    Label {
                        objectName: "miniQuestion"
                        Layout.fillWidth: true
                        visible: mini.latest !== null
                        text: mini.latest ? mini.latest.question : ""
                        wrapMode: Text.Wrap
                        maximumLineCount: 2
                        elide: Text.ElideRight
                        color: ui.muted
                        font.pixelSize: 12
                        font.weight: Font.DemiBold
                    }
                    Label {
                        objectName: "miniAnswer"
                        Layout.fillWidth: true
                        text: !mini.latest ? (backend.recording ? qsTr("Questions and suggestions show up here.") : qsTr("Start a recording in Soprin."))
                            : mini.latest.phase === "answered" ? mini.latest.html
                            : mini.latest.phase === "thinking" ? qsTr("Thinking…")
                            : mini.latest.phase === "failed" ? mini.latest.error
                            : qsTr("Press A for a suggested answer.")
                        textFormat: Text.StyledText
                        wrapMode: Text.Wrap
                        color: mini.latest && mini.latest.phase === "answered" ? ui.text : ui.faint
                        font.pixelSize: 15
                        lineHeight: 1.3
                    }
                }
            }
        }
    }
}
