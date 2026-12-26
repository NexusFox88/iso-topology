"""Stage only manifest-listed public downloads for the Pages artifact."""
from site_assets import ROOT, build

if __name__ == '__main__':
    build(ROOT / 'dist/playground/files')
