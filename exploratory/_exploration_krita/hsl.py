def hsl_to_rgb(h, s, l):
    c = (1 - abs(2 * l - 1)) * s
    x = c * (1 - abs((h / 60) % 2 - 1))
    m = l - c / 2
    if 0 <= h < 60:
        r, g, b = c, x, 0
    elif 60 <= h < 120:
        r, g, b = x, c, 0
    elif 120 <= h < 180:
        r, g, b = 0, c, x
    elif 180 <= h < 240:
        r, g, b = 0, x, c
    elif 240 <= h < 300:
        r, g, b = x, 0, c
    elif 300 <= h < 360:
        r, g, b = c, 0, x
    return (r + m, g + m, b + m)



#Examle: 
from krita import Krita, ManagedColor

# Step 2: Get the converted RGB values
h, s, l = 60, 1.0, 0.5  # Example HSL values for yellow
r, g, b = hsl_to_rgb(h, s, l)

# Step 3: Set color components in Krita
canvas = Krita.instance().activeDocument().activeCanvas()  # Assuming you have an active canvas

colorYellow = ManagedColor("RGBA", "U8", "")
yellowComponents = colorYellow.components()
yellowComponents[0] = r
yellowComponents[1] = g
yellowComponents[2] = b
yellowComponents[3] = 1.0  # Alpha (opacity)
colorYellow.setComponents(yellowComponents)

# Apply color to the canvas foreground
active_view = Krita.instance().activeWindow().activeView()
active_view.setForeGroundColor(colorYellow.colorForCanvas(canvas))
