import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import "fmt.js" as Fmt

Item {
    id: page

    property alias searchInput: search

    function minutes(seconds) {
        return qsTr("%Ln min", "", Math.max(1, Math.round(seconds / 60)))
    }
    function when(date, language) {
        return date.toLocaleDateString(Qt.locale(), Locale.ShortFormat) + " · " + date.toLocaleTimeString(Qt.locale(), Locale.ShortFormat)
    }

    RowLayout {
        anchors.fill: parent
        anchors.margins: 20
        spacing: 16

        ColumnLayout {
            Layout.preferredWidth: 320
            Layout.maximumWidth: 320
            Layout.fillHeight: true
            spacing: 12

            RowLayout {
                Label { text: qsTr("History"); font.pixelSize: 22; font.weight: Font.DemiBold; color: ui.text }
                Item { Layout.fillWidth: true }
                Label { text: qsTr("%Ln meetings", "", backend.meetings.count); color: ui.faint; font.pixelSize: 12 }
            }
            FindField {
                id: search
                objectName: "historySearch"
                Layout.fillWidth: true
                placeholder: qsTr("Search by title")
                onTextChanged: backend.meetings.query = text
            }
            ListView {
                id: list
                objectName: "meetingList"
                Layout.fillWidth: true
                Layout.fillHeight: true
                clip: true
                spacing: 6
                model: backend.meetings
                boundsBehavior: Flickable.StopAtBounds
                ScrollBar.vertical: ScrollBar {}
                delegate: AbstractButton {
                    id: card
                    required property string dir
                    required property string title
                    required property date start
                    required property real duration
                    required property int lines
                    readonly property bool selected: backend.historyDir === dir
                    width: ListView.view.width
                    implicitHeight: 72
                    hoverEnabled: true
                    focusPolicy: Qt.NoFocus
                    onClicked: backend.openMeeting(dir)
                    background: Rectangle {
                        radius: Math.min(ui.radius * 1.5, 12)
                        color: card.selected ? Qt.rgba(ui.accent.r, ui.accent.g, ui.accent.b, ui.light ? 0.10 : 0.14)
                                             : card.hovered ? ui.raised : ui.surface
                        border.color: card.selected ? Qt.rgba(ui.accent.r, ui.accent.g, ui.accent.b, 0.5) : ui.border
                        Behavior on color { ColorAnimation { duration: 120 } }
                    }
                    contentItem: ColumnLayout {
                        spacing: 6
                        Label {
                            Layout.fillWidth: true
                            Layout.leftMargin: 14
                            Layout.rightMargin: 14
                            text: card.title
                            elide: Text.ElideRight
                            font.pixelSize: 14
                            font.weight: Font.DemiBold
                            color: ui.text
                        }
                        RowLayout {
                            Layout.leftMargin: 14
                            Layout.rightMargin: 14
                            spacing: 12
                            Label { text: page.when(card.start, translator.language); color: ui.muted; font.pixelSize: 12; Layout.fillWidth: true; elide: Text.ElideRight }
                            Row {
                                spacing: 4
                                Glyph { name: "clock"; size: 12; color: ui.faint; anchors.verticalCenter: parent.verticalCenter }
                                Label { text: page.minutes(card.duration); color: ui.faint; font.pixelSize: 12 }
                            }
                            Row {
                                spacing: 4
                                Glyph { name: "lines"; size: 12; color: ui.faint; anchors.verticalCenter: parent.verticalCenter }
                                Label { text: card.lines.toLocaleString(Qt.locale(), 'f', 0); color: ui.faint; font.pixelSize: 12 }
                            }
                        }
                    }
                }
            }
            Label {
                Layout.fillWidth: true
                visible: list.count === 0
                horizontalAlignment: Text.AlignHCenter
                wrapMode: Text.Wrap
                text: search.text === "" ? qsTr("No meetings yet. Record one on the Live page.") : qsTr("No meeting has that title.")
                color: ui.muted
            }
        }

        Rectangle {
            Layout.fillWidth: true
            Layout.fillHeight: true
            radius: Math.min(ui.radius * 1.5, 16)
            color: ui.sidebar
            border.color: ui.border
            clip: true

            ColumnLayout {
                anchors.centerIn: parent
                visible: backend.historyDir === ""
                spacing: 12
                Rectangle {
                    Layout.alignment: Qt.AlignHCenter
                    Layout.preferredWidth: 72
                    Layout.preferredHeight: 72
                    radius: 36
                    color: ui.raised
                    Glyph { anchors.centerIn: parent; name: "history"; size: 32; color: ui.accent; stroke: 1.6 }
                }
                Label { Layout.alignment: Qt.AlignHCenter; text: qsTr("Pick a meeting to read it"); font.pixelSize: 16; color: ui.text }
                Label { Layout.alignment: Qt.AlignHCenter; text: qsTr("Every meeting is saved as text and audio in its own folder."); color: ui.muted }
            }

            ColumnLayout {
                anchors.fill: parent
                visible: backend.historyDir !== ""
                spacing: 0

                RowLayout {
                    Layout.fillWidth: true
                    Layout.margins: 18
                    spacing: 10
                    ColumnLayout {
                        Layout.fillWidth: true
                        spacing: 4
                        Label {
                            objectName: "historyTitle"
                            Layout.fillWidth: true
                            text: backend.historyTitle
                            elide: Text.ElideRight
                            font.pixelSize: 20
                            font.weight: Font.DemiBold
                            color: ui.text
                        }
                        Label {
                            text: backend.historyStart.getTime() ? page.when(backend.historyStart, translator.language) + " · " + Fmt.clock(backend.historyDuration) + " · " + qsTr("%Ln lines", "", backend.history.count) : ""
                            color: ui.muted
                            font.pixelSize: 12
                        }
                    }
                    IconButton { glyph: "copy"; tip: qsTr("Copy the transcript"); onClicked: backend.copyHistory() }
                    IconButton { glyph: "folder"; tip: qsTr("Open the meeting folder"); onClicked: backend.openFolder(backend.historyDir) }
                }
                Rectangle { Layout.fillWidth: true; Layout.preferredHeight: 1; color: ui.border }
                ListView {
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    Layout.topMargin: 6
                    clip: true
                    model: backend.history
                    boundsBehavior: Flickable.StopAtBounds
                    ScrollBar.vertical: ScrollBar {}
                    delegate: TranscriptBubble { animate: false }
                }
            }
        }
    }
}
