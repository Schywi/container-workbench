from krita import *
from http.server import BaseHTTPRequestHandler, HTTPServer
from PyQt5.QtCore import QThreadPool, QRunnable, pyqtSignal, QObject, pyqtSlot,QBuffer
import logging
import threading
import json
import base64

## imports only work when the extension is built when krita launch
import redis
from dotenv import load_dotenv
load_dotenv() # Load environment variables

REDIS_URL = os.getenv("REDIS_URL_STRING")
redis_client = redis.StrictRedis.from_url(REDIS_URL, decode_responses=True)


logging.basicConfig(level=logging.INFO, format="%(asctime)s - %(message)s")


# WorkerSignals for communication between threads
class WorkerSignals(QObject):
    finished = pyqtSignal()
    error = pyqtSignal(tuple)
    trigger_pencil = pyqtSignal()  # Signal to trigger pencil action
    set_color = pyqtSignal(dict)  # Data for set_color (e.g., RGBA values)
    set_brush = pyqtSignal(str)  # Data for set_brush (preset name)
    get_brush = pyqtSignal()  # Data for set_brush (preset name)
    toggle_pencil = pyqtSignal()



# HTTP Request Handler
class RequestHandler(BaseHTTPRequestHandler):

    def do_POST(self):
        """Handle POST requests and emit appropriate signals."""
        content_length = int(self.headers["Content-Length"])
        post_data = self.rfile.read(content_length)
        try:
            data = json.loads(post_data)
        except json.JSONDecodeError:
            self._send_response(400, {"error": "Invalid JSON."})
            return

        if self.path == "/color":
            self.server.signals.set_color.emit(data.get("color", {}))
            self._send_response(200, {"message": "Set color triggered."})
        elif self.path == "/toggle_pencil":
            self.server.signals.toggle_pencil.emit()
            self._send_response(200, {"message": "Toggle pencil triggered."})
        elif self.path == "/brush":
            self.server.signals.set_brush.emit(data.get("preset", ""))
            self._send_response(200, {"message": "Set brush triggered."})
        else:
            self._send_response(404, {"error": "Endpoint not found."})

    def do_GET(self):
        logging.info(f"Received GET request for path: {self.path}")

       # if self.path == "/":
            # Emit the signal to trigger the action in the main thread
          #  self.server.signals.trigger_pencil.emit()
           # self._send_response(200, {"message": "Switched to pencil/brush."})
        if self.path == "/brush":
            # Emit the signal to trigger the action in the main thread
            self.server.signals.get_brush.emit()
            self._send_response(200, {"message": "Get all Brush presets"})
        else:
            self._send_response(404, {"error": "Endpoint not found."})

    def _send_response(self, status_code, content):
        """Send a JSON response."""
        logging.info(f"Sending response: Status {status_code}, Content: {content}")
        json_content = json.dumps(content).encode("utf-8")
        self.send_response(status_code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(json_content)))
        self.end_headers()
        self.wfile.write(json_content)


# HTTP Server Worker
class HTTPServerWorker(QRunnable):
    def __init__(self, port, signals):
        super().__init__()
        self.port = port
        self.signals = signals
        self.server = None

    def run(self):
        try:
            logging.info("Starting HTTP server on port %s...", self.port)
            # Set up and run the HTTP server
            self.server = HTTPServer(("0.0.0.0", self.port), RequestHandler)
            self.server.signals = self.signals  # Attach signals to the server
            self.server.serve_forever()
        except Exception as e:
            self.signals.error.emit((type(e), e, str(e)))
        finally:
            self.signals.finished.emit()


# Action handler class for handling actions like switching to pencil
# Runs on the main thread
# the functions run on the current window and view (if there is any that executes in another it will explicity say so)
class ActionHandler:
    def __init__(self):
        self._krita = Krita.instance()
        self._window = self._krita.activeWindow()
        self._view = self._window.activeView()
        self.is_brush = False
        self.is_doc = False
    
    def set_color(self, color_data):
        logging.info("Starting to change color")
        """Set the foreground color in Krita."""
        try:
           # if not self.is_doc: # do not allow to use if doc 
              #  logging.info("Canvas document was not actived")
             #   return
            color = ManagedColor("RGBA", "U8", "")
            components = color.components()
            components[0] = color_data.get("r", 0) / 255.0
            components[1] = color_data.get("g", 0) / 255.0
            components[2] = color_data.get("b", 0) / 255.0
            components[3] = color_data.get("a", 1.0)  # Assuming `a` is between 0 and 1

            color.setComponents(components)
            self._view.setForeGroundColor(color)
            logging.info(f"Foreground color set to: {color_data}")
        except Exception as e:
            logging.error(f"Error in 'set_color': {e}")
  
    def toggle_pencil(self):
        logging.info("Starting to toggle pencil")
        """Toggle the pencil/brush tool."""
        try:
           # if not self.is_doc: # do not allow to use if doc 
            #    logging.info("Canvas document was not actived")
            #    return
            self._krita.action("freehand_brush_tool").trigger()
            self.is_brush = True
            logging.info("Toggled pencil/brush.")
        except Exception as e:
            logging.error(f"Error in 'toggle_pencil': {e}")

    def get_brush(self):
        logging.info("Starting to load all brush presets")
        self._krita.action("freehand_brush_tool").trigger()
        self.is_brush = True
        brush_presets = self._krita.resources("preset")
        brushes = []
        for name in brush_presets:
                """Get the brush preset in Krita."""
                try:
                    if "Erase" in name:
                        continue
                    resource = brush_presets[name]
                    image = resource.image()  # Get the QImage associated with the brush preset

                    # Convert QImage to a byte array in PNG format
                    byte_array = QBuffer()
                    byte_array.open(QBuffer.WriteOnly)
                    image.save(byte_array, "PNG")  # Save the QImage as PNG to the buffer
                    byte_data = byte_array.data()

                    # Encode the byte array to base64
                    base64_image = base64.b64encode(byte_data).decode("utf-8")

                    # Append the brush details to the list
                    brushes.append({
                        "name": name,
                        "image": base64_image
                    })
                
                except Exception as e:
                    logging.error(f"Error in 'get_brush': {e}")
        return  brushes

    def set_brush(self, preset_name):
                logging.info("Starting to change brush preset")
                """Set the brush preset in Krita.
                This exploratory path assumes an active document because Krita
                does not expose a clearer failure mode when no document is open.
                """
                try:
                    print("Is_doc", self.is_doc , preset_name.get())
                  #  if not self.is_doc: # do not allow to use if doc 
                     #   logging.info(f"Canvas document was not active: {self.is_doc}")
                    #    return
                    presets = self._krita.resources("preset")
                    matching_preset = presets.get(presets)
                    if matching_preset:
                        # active_view.setBrushPreset(matching_preset)
                        self._view.setCurrentBrushPreset(matching_preset)
                        self._view.setBrushSize(34) # in pixels # could use a specific endpoint?
                        self._view.setPaintingOpacity(1) # 0-1
                        self._view.setPaintingFlow(1.0) # 0-1
                        logging.info(f"Brush preset changed to: {preset_name}")
                    else:
                        logging.error("Preset not found.")
                except Exception as e:
                    logging.error(f"Error in 'set_brush': {e}")
            
    def setup_doc(self):
                """Create a new document."""
                logging.info("Starting to create document")
                try:
                   
                    doc = self._krita.createDocument(1000, 1000, "New Doc", "RGBA", "U8", "", 300.0)
                    self._window.addView(doc)
                    qwin = self._window.qwindow()

                    mdi = qwin.findChild(QMdiArea)
                    mdi.currentSubWindow().showMaximized()

                    layer = doc.activeNode()
                    layer.setOpacity(255)  # 255 represents 100% as of krita docs
                    doc.refreshProjection()
                    self._krita.action('view_show_canvas_only').trigger()

                    self.is_doc = True
                    logging.info("Document created and resized.")
                except Exception as e:
                    logging.error(f"Error in 'setup_canvas': {e}")


# Main ExtensionTemplate class
class ExtensionTemplate(Extension):
    def __init__(self, parent):
        super().__init__(parent)
        self.thread_pool = QThreadPool()
        self.signals = WorkerSignals()
       
        # Instantiate ActionHandler to handle actions
        self.action_handler = ActionHandler()
     
        # Connect HTTP server signal to action handling
        #self.signals.trigger_pencil.connect(self.action_handler._trigger_action)
        
        self.action_handler.setup_doc()
        self.signals.set_color.connect(self.action_handler.set_color)
        self.signals.toggle_pencil.connect(self.action_handler.toggle_pencil)
        self.signals.set_brush.connect(self.action_handler.set_brush)
        self.signals.get_brush.connect(self.action_handler.get_brush)
       

    def system_start(self):
        logging.info("Starting HTTP server in background thread.")
        worker = HTTPServerWorker(5000, self.signals)
        worker.signals.finished.connect(self.on_server_finished)
        self.thread_pool.start(worker)

    def setup(self):
        logging.info("Setting up ExtensionTemplate when Krita starts.")
        self.system_start()

    def on_server_finished(self):
        logging.info("HTTP server thread finished.")


# Initialize and run Krita extension
def start_extension():
    extension = ExtensionTemplate(Krita.instance())
    extension.setup()

start_extension()
