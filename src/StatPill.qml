import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Rectangle {
    id: root

    property string glyph
    property string text
    property color tone: ui.muted

    implicitHeight: 30
    implicitWidth: row.implicitWidth + 22
    radius: 15
    color: ui.surface
    border.color: ui.border

    RowLayout {
        id: row
        anchors.centerIn: parent
        spacing: 6
        Glyph { name: root.glyph; size: 14; color: root.tone }
        Label { text: root.text; color: root.tone === ui.muted ? ui.muted : root.tone; font.pixelSize: 12; font.weight: Font.Medium }
    }
}
