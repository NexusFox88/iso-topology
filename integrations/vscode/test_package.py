"""Channel checks for platform-specific desktop extension packages."""
import unittest
from xml.etree import ElementTree as ET

from check_package import check_channel


class ReleaseChannelTest(unittest.TestCase):
    def test_stable_and_preview_are_mutually_exclusive(self):
        metadata = ET.fromstring('<PackageManifest xmlns="urn:vsix"><Properties/></PackageManifest>')
        check_channel(metadata, 'stable')
        with self.assertRaises(ValueError):
            check_channel(metadata, 'preview')
        properties = metadata.find('{*}Properties')
        flag = dict(Id='Microsoft.VisualStudio.Code.PreRelease', Value='true')
        ET.SubElement(properties, 'Property', flag)
        check_channel(metadata, 'preview')
        with self.assertRaises(ValueError):
            check_channel(metadata, 'stable')
        ET.SubElement(properties, 'Property', flag)
        with self.assertRaises(ValueError):
            check_channel(metadata, 'preview')

    def test_unknown_channel_fails_closed(self):
        with self.assertRaises(ValueError):
            check_channel(ET.Element('PackageManifest'), 'other')
