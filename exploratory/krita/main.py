from flask import Flask, request, jsonify
from PyQt5.QtGui import QColor
from krita import Krita, Document

app = Flask(__name__)
krita_instance = Krita.instance()
doc = krita_instance.activeDocument()




@app.route("/zoom", methods=["POST"])
# This preserves the original zoom-control experiment through Krita actions.
def zoom():
    action = request.json.get("action")
    if action == 1:
        krita_instance.action("zoom_in").trigger()
        return jsonify({"message": "Zoomed in."})
    elif action == 2:
        krita_instance.action("zoom_out").trigger()
        return jsonify({"message": "Zoomed out."})
    return jsonify({"error": "Invalid action."}), 400

@app.route("/toggle_eraser", methods=["POST"])
# This switches the active tool to Krita's eraser action.
def toggle_eraser():
    krita_instance.action("erase_action").trigger()
    return jsonify({"message": "Switched to eraser."})





@app.route("/move_tool", methods=["POST"])
## Pan tool vs Move tool
def move_tool():
    krita_instance.action("move_tool").trigger()
    return jsonify({"message": "Switched to move tool."})





@app.route("/set_document", methods=["POST"])
# This preserves the initial document bootstrap used by the control bridge.
def set_document():
    global doc
    if not doc:
        doc = krita_instance.createDocument(1000, 1000, "New Doc", "RGBA", "U8", "", 300.0)
        krita_instance.activeWindow().addView(doc)
    doc.setResolution(300)
    doc.resizeImage(1000, 1000)
    return jsonify({"message": "Document set to 300 DPI, 1000x1000."})


@app.route("/show_canvas_only", methods=["POST"])
# This toggles fullscreen as a rough "canvas only" mode.
# The original experiment noted that document tabs still remained visible.
def show_canvas_only():
    krita_instance.action("toggle_fullscreen").trigger()
    return jsonify({"message": "Canvas only mode enabled."})


@app.route("/set_color", methods=["POST"])
# This endpoint applies a foreground color directly to the active view.
def set_color():
    hex_color = request.json.get("color")
    if hex_color:
        color = QColor(hex_color)
        krita_instance.activeWindow().activeView().setForeGroundColor(color)
        return jsonify({"message": f"Color set to {hex_color}."})
    return jsonify({"error": "Invalid color."}), 400

@app.route("/toggle_pencil", methods=["POST"])
# The bridge switches Krita into the default freehand brush tool.
def toggle_pencil():
    krita_instance.action("freehand_brush_tool").trigger()
    return jsonify({"message": "Switched to pencil/brush."})


@app.route("/set_brush", methods=["POST"])
# This selects a brush preset by name from Krita's preset registry.
def set_brush():
    preset_name = request.json.get("preset")
    brush_presets = krita_instance.resources("preset")
    matching_preset = next((p for p in brush_presets if p.name() == preset_name), None)
    if matching_preset:
        krita_instance.activeWindow().activeView().setBrushPreset(matching_preset)
        return jsonify({"message": f"Brush changed to {preset_name}."})
    return jsonify({"error": "Preset not found."}), 404


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=5000)
