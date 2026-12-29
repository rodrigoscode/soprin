import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import "fmt.js" as Fmt

Item {
    id: page

    property alias searchInput: search
    property alias tab: detailTabs.tab
    QtObject { id: detailTabs; property int tab: 0 }

    Connections {
        target: backend
        function onHistoryChanged() { page.tab = backend.historyNotes !== "" ? 0 : 1 }
    }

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
                Label { text: qsTr("History"); font.family: ui.display; font.pixelSize: 30; font.weight: Font.Medium; color: ui.text }
                Item { Layout.fillWidth: true }
                Label { text: qsTr("%Ln meetings", "", backend.meetings.count); color: ui.faint; font.pixelSize: 12 }
            }
            Rectangle {
                Layout.fillWidth: true
                Layout.preferredHeight: 40
                radius: Math.min(ui.radius, 20)
                color: ui.surface
                border.color: recallField.activeFocus ? ui.accent : ui.border
                RowLayout {
                    anchors.fill: parent
                    anchors.leftMargin: 12
                    anchors.rightMargin: 6
                    spacing: 8
                    Glyph { name: "sparkles"; size: 14; color: ui.accent }
                    TextInput {
                        id: recallField
                        objectName: "recallField"
                        Layout.fillWidth: true
                        color: ui.text
                        selectionColor: ui.accent
                        selectedTextColor: ui.onAccent
                        font.pixelSize: 13
                        clip: true
                        Keys.onReturnPressed: { backend.recall(text); text = "" }
                        Keys.onEnterPressed: { backend.recall(text); text = "" }
                        Keys.onEscapePressed: focus = false
                        Label {
                            anchors.fill: parent
                            visible: recallField.text === ""
                            text: qsTr("Ask about all your meetings…")
                            color: ui.faint
                            font.pixelSize: 13
                            elide: Text.ElideRight
                        }
                    }
                }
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
                visible: backend.historyDir !== "" && backend.recallQuestion === ""
                spacing: 0

                RowLayout {
                    Layout.fillWidth: true
                    Layout.margins: 18
                    Layout.bottomMargin: 10
                    spacing: 10
                    ColumnLayout {
                        Layout.fillWidth: true
                        spacing: 4
                        Label {
                            objectName: "historyTitle"
                            Layout.fillWidth: true
                            text: backend.historyTitle
                            elide: Text.ElideRight
                            font.family: ui.display
                            font.pixelSize: 34
                            font.weight: Font.Medium
                            color: ui.text
                        }
                        Label {
                            Layout.fillWidth: true
                            elide: Text.ElideRight
                            text: backend.historyStart.getTime() ? page.when(backend.historyStart, translator.language) + " · " + Fmt.clock(backend.historyDuration) + " · " + qsTr("%Ln lines", "", backend.history.count) : ""
                            color: ui.muted
                            font.pixelSize: 12
                        }
                        TalkBar {
                            objectName: "historyTalk"
                            Layout.topMargin: 4
                            barWidth: 100
                            me: backend.history.meSeconds
                            others: backend.history.othersSeconds
                            words: backend.history.meWords
                            people: backend.history.people
                        }
                    }
                    IconButton { glyph: "copy"; tip: page.tab === 0 && backend.historyNotes !== "" ? qsTr("Copy the notes") : qsTr("Copy the transcript"); onClicked: page.tab === 0 && backend.historyNotes !== "" ? backend.copyText(backend.historyNotes) : backend.copyHistory() }
                    IconButton { glyph: "folder"; tip: qsTr("Open the meeting folder"); onClicked: backend.openFolder(backend.historyDir) }
                }
                Label {
                    objectName: "historyContext"
                    Layout.fillWidth: true
                    Layout.leftMargin: 18
                    Layout.rightMargin: 18
                    Layout.bottomMargin: 8
                    visible: backend.historyContext !== ""
                    text: qsTr("Context: %1").arg(backend.historyContext)
                    wrapMode: Text.Wrap
                    maximumLineCount: 2
                    elide: Text.ElideRight
                    color: ui.muted
                    font.pixelSize: 12
                }
                RowLayout {
                    Layout.fillWidth: true
                    Layout.leftMargin: 18
                    Layout.rightMargin: 18
                    spacing: 24
                    Repeater {
                        model: [qsTr("Notes"), qsTr("Transcript")]
                        delegate: Item {
                            id: tabLink
                            required property int index
                            required property string modelData
                            readonly property bool selected: page.tab === index
                            objectName: index === 0 ? "notesTab" : "transcriptTab"
                            signal clicked()
                            onClicked: page.tab = index
                            implicitWidth: tabLabel.implicitWidth
                            implicitHeight: tabLabel.implicitHeight + 14
                            Label {
                                id: tabLabel
                                text: tabLink.modelData
                                color: tabLink.selected ? ui.text : ui.muted
                                font.pixelSize: 14
                                font.weight: tabLink.selected ? Font.DemiBold : Font.Normal
                            }
                            Rectangle {
                                anchors.bottom: parent.bottom
                                width: parent.width
                                height: 2
                                radius: 1
                                color: ui.text
                                visible: tabLink.selected
                            }
                            HoverHandler { cursorShape: Qt.PointingHandCursor }
                            TapHandler { onTapped: tabLink.clicked() }
                        }
                    }
                    Item { Layout.fillWidth: true }
                }
                Rectangle { Layout.fillWidth: true; Layout.preferredHeight: 1; color: ui.border }

                Item {
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    visible: page.tab === 0

                    Flickable {
                        anchors.fill: parent
                        visible: backend.historyNotes !== ""
                        clip: true
                        contentHeight: notesColumn.implicitHeight + 40
                        boundsBehavior: Flickable.StopAtBounds
                        ScrollBar.vertical: ScrollBar {}
                        ColumnLayout {
                            id: notesColumn
                            x: 22
                            y: 18
                            width: parent.width - 44
                            spacing: 14
                            Label {
                                objectName: "readingTime"
                                text: qsTr("%Ln min read", "", Math.max(1, Math.ceil(backend.historyNotes.split(/\s+/).length / 200)))
                                color: ui.faint
                                font.pixelSize: 12
                            }
                            Label {
                                objectName: "historyNotes"
                                Layout.fillWidth: true
                                Layout.maximumWidth: 720
                                text: backend.historyNotes
                                textFormat: Text.MarkdownText
                                wrapMode: Text.Wrap
                                color: ui.text
                                font.pixelSize: 15
                                lineHeight: 1.45
                                onLinkActivated: (link) => Qt.openUrlExternally(link)
                            }
                            NotesWriter { Layout.alignment: Qt.AlignLeft; again: true }
                        }
                    }

                    ColumnLayout {
                        anchors.centerIn: parent
                        width: Math.min(parent.width - 60, 420)
                        visible: backend.historyNotes === ""
                        spacing: 12
                        Glyph { Layout.alignment: Qt.AlignHCenter; name: "notes"; size: 30; stroke: 1.5; color: ui.faint }
                        Label {
                            Layout.fillWidth: true
                            horizontalAlignment: Text.AlignHCenter
                            wrapMode: Text.Wrap
                            text: qsTr("No notes for this meeting yet. The assistant can write them from the transcript: summary, decisions, actions and open questions.")
                            color: ui.muted
                        }
                        NotesWriter { Layout.alignment: Qt.AlignHCenter }
                    }
                }

                ColumnLayout {
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    visible: page.tab === 1
                    spacing: 0
                    RowLayout {
                        objectName: "refinedBadge"
                        visible: backend.historyRefined
                        Layout.leftMargin: 18
                        Layout.topMargin: 10
                        spacing: 6
                        Glyph { name: "sparkles"; size: 13; stroke: 1.8; color: ui.success }
                        Label { text: qsTr("Revised by Wispr Flow after the meeting"); color: ui.muted; font.pixelSize: 12 }
                    }
                    Timeline {
                        objectName: "historyTimeline"
                        Layout.fillWidth: true
                        Layout.leftMargin: 18
                        Layout.rightMargin: 18
                        Layout.topMargin: 10
                        model: backend.history
                        duration: Math.max(backend.history.end, backend.historyDuration)
                        onPicked: (row) => historyList.positionViewAtIndex(row, ListView.Beginning)
                    }
                    PeopleRow {
                        objectName: "historyPeople"
                        Layout.fillWidth: true
                        Layout.leftMargin: 18
                        Layout.rightMargin: 18
                        Layout.topMargin: 6
                        people: backend.history.people
                        total: backend.history.meSeconds + backend.history.othersSeconds
                        onRenameRequested: (person, name, number) => historyRename.ask(person, name, number)
                    }
                    ListView {
                        id: historyList
                        objectName: "historyList"
                        Layout.fillWidth: true
                        Layout.fillHeight: true
                        Layout.topMargin: 6
                        clip: true
                        model: backend.history
                        section.property: "group"
                        boundsBehavior: Flickable.StopAtBounds
                        ScrollBar.vertical: ScrollBar {}
                        delegate: TranscriptBubble {
                            animate: false
                            onRenameRequested: (person, name, number) => historyRename.ask(person, name, number)
                        }
                    }
                }
            }

            ColumnLayout {
                objectName: "recallView"
                anchors.fill: parent
                anchors.margins: 22
                visible: backend.recallQuestion !== ""
                spacing: 14
                RowLayout {
                    Layout.fillWidth: true
                    Glyph { name: "sparkles"; size: 18; color: ui.accent }
                    Label {
                        Layout.fillWidth: true
                        text: backend.recallQuestion
                        wrapMode: Text.Wrap
                        font.pixelSize: 17
                        font.weight: Font.DemiBold
                        color: ui.text
                    }
                    IconButton { glyph: "copy"; tip: qsTr("Copy the answer"); enabled: backend.recallAnswer !== ""; onClicked: backend.copyText(backend.recallAnswer) }
                    IconButton { glyph: "close"; tip: qsTr("Back to the meeting"); onClicked: backend.clearRecall() }
                }
                Label {
                    Layout.fillWidth: true
                    text: qsTr("Answered from all your recorded meetings")
                    color: ui.faint
                    font.pixelSize: 12
                }
                RowLayout {
                    visible: backend.recalling
                    spacing: 10
                    BusyIndicator { running: backend.recalling; Layout.preferredWidth: 24; Layout.preferredHeight: 24 }
                    Label { text: qsTr("Reading your meetings…"); color: ui.muted }
                }
                Flickable {
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    clip: true
                    contentHeight: recallText.implicitHeight
                    boundsBehavior: Flickable.StopAtBounds
                    ScrollBar.vertical: ScrollBar {}
                    Label {
                        id: recallText
                        objectName: "recallAnswer"
                        width: parent.width
                        text: backend.html(backend.recallAnswer)
                        textFormat: Text.StyledText
                        wrapMode: Text.Wrap
                        color: ui.text
                        font.pixelSize: 15
                        lineHeight: 1.35
                    }
                }
            }
        }
    }

    RenamePopup {
        id: historyRename
        objectName: "historyRename"
        onRenamed: (person, name) => backend.rename(backend.historyDir, person, name)
    }
}
