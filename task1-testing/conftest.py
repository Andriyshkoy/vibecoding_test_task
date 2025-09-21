from __future__ import annotations

import importlib.util
import os
import sys
from pathlib import Path

# Ensure project sources are importable when running tests from repo root
ROOT = Path(__file__).resolve().parents[1]
SRC_DIR = ROOT / "app" / "src"
if str(SRC_DIR) not in sys.path:
    sys.path.insert(0, str(SRC_DIR))

# Default to using an in-memory SQLite URL for components that rely on DATABASE_URL.
os.environ.setdefault("DATABASE_URL", "sqlite+aiosqlite:///:memory:")

# Expose helpers from utils.py under an import-friendly module name.
UTILS_MODULE_NAME = "task_1_testing_utils"
UTILS_PATH = Path(__file__).with_name("utils.py")
if UTILS_PATH.exists() and UTILS_MODULE_NAME not in sys.modules:
    spec = importlib.util.spec_from_file_location(UTILS_MODULE_NAME, UTILS_PATH)
    if spec and spec.loader:  # pragma: no branch - defensive guard
        module = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(module)
        sys.modules[UTILS_MODULE_NAME] = module
