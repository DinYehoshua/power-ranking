"""Unit tests for the flag pipeline scripts (standard library only)."""

import sys
import tempfile
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(REPO_ROOT))
sys.path.insert(0, str(REPO_ROOT / "tools"))
sys.path.insert(0, str(REPO_ROOT / "tools" / "flags"))

import audit_assets  # noqa: E402
import batch_process  # noqa: E402


class CollectInputFilesTest(unittest.TestCase):
    def test_collects_only_flag_images_sorted(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for name in ("us.svg", "IL.SVG", "notes.txt", "fr.png", "readme.md"):
                (root / name).write_bytes(b"x")
            (root / "nested").mkdir()
            (root / "nested" / "de.svg").write_bytes(b"x")

            found = [p.name for p in batch_process.collect_input_files(root)]

            self.assertEqual(found, ["fr.png", "IL.SVG", "us.svg"])

    def test_output_path_changes_extension(self):
        self.assertEqual(
            batch_process.get_output_path(Path("flags/svg/il.svg"), Path("out")),
            Path("out/il.png"),
        )


class AuditAssetsTest(unittest.TestCase):
    def make_assets(self, root: Path, svgs: dict, pngs: dict) -> None:
        for subdir, files in (("svg", svgs), ("png_ready", pngs)):
            directory = root / "flags" / subdir
            directory.mkdir(parents=True)
            for name, content in files.items():
                (directory / name).write_bytes(content)

    def test_matching_sets_pass(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.make_assets(
                root,
                {"il.svg": b"<svg/>", "us.svg": b"<svg/>"},
                {"il.png": b"png-il", "us.png": b"png-us"},
            )
            self.assertEqual(audit_assets.audit(root), 0)

    def test_missing_counterpart_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.make_assets(root, {"il.svg": b"<svg/>"}, {})
            self.assertEqual(audit_assets.audit(root), 1)

    def test_identical_groups(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            files = {}
            for name, content in (("no", b"same"), ("sj", b"same"), ("il", b"diff")):
                path = root / f"{name}.svg"
                path.write_bytes(content)
                files[name] = path
            self.assertEqual(audit_assets.identical_groups(files), [["no", "sj"]])


if __name__ == "__main__":
    unittest.main()


class FrameFlagTest(unittest.TestCase):
    def test_frame_is_fixed_3_to_2_for_extreme_aspect_ratios(self):
        import make_web_derivatives
        from PIL import Image

        for size in ((2048, 1078), (2048, 2048), (2048, 2497)):
            flag = Image.new("RGBA", size, (200, 30, 30, 255))
            framed = make_web_derivatives.frame_flag(flag, 480)
            self.assertEqual(framed.size, (480, 320))
            self.assertEqual(framed.mode, "RGB")
