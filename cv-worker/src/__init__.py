"""SYNOSIS two-class defect detection runtime."""

MODEL_NAME = "surface-defect-detector"
MODEL_VERSION = "0.1.0"
CLASS_NAMES = ("background", "scratch", "dent")
CLASS_TO_ID = {name: index for index, name in enumerate(CLASS_NAMES)}

