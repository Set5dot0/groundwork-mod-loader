"""Package verified Earthwork terrain changes for the launcher."""

import argparse
from hashlib import sha256
import json
from pathlib import Path
import re
from zipfile import ZIP_DEFLATED, ZipFile


MAP_NAME = 'main-map-perimeter-railway-loading-stops-earthwork.groundwork-simulator-map'
MAP_ID = 'map-f0a56411-9e31-5c28-9ec2-1e5212a93afd'
SURVEYS = (
    ('3e19701655bd', '4aea0f1c9511273cf01bc3eeb724a93d48612439bb5b65dac092f3a3ab17e671'),
    ('7b6952967f08', 'e8079032f4b69a1b913cb60a330ded978df1205a3c78b1d841bf900510c4ca06'),
)
EDITABLE = (
    'project.json',
    'terrain/base-height.f32',
    'terrain/runtime-height.f32',
    'terrain/base-surface.u8',
    'terrain/runtime-surface.u8',
    'terrain/base-grass.u8',
    'terrain/runtime-grass.u8',
    'terrain/material-surface.u8',
)
RAILWAY_ASSET = 'megacity-vehicles-train-01'


def compensated_project(data, report):
    assert sha256(data).hexdigest() == report['original_project']
    project = json.loads(data)
    markers = {row['id']: row for row in report['compensated_markers']}
    for entity in project['entities']:
        marker = markers.pop(entity['id'], None)
        if marker is None:
            continue
        before, after = marker['old_position'], marker['new_position']
        assert entity['assetId'] == RAILWAY_ASSET and entity['position'] == before
        assert before[0] == after[0] and before[2] == after[2]
        assert abs(after[1] + marker['terrain_rise_m'] - before[1]) < 1e-6
        entity['position'] = after
    assert not markers, markers
    return json.dumps(project, separators=(',', ':'), ensure_ascii=False).encode()


def project_identity(data):
    # Compact pinned projects store the terrain dimensions before entities.
    end = data.index(b',"entities":[')
    header = json.loads(data[:end] + b'}')
    identifiers = re.findall(rb'"id":"(map-[0-9a-f-]+)"', data)
    slugs = re.findall(rb'"slug":"(main-map-[a-z0-9-]+)"', data)
    assert len(identifiers) == len(slugs) == 1
    return identifiers[0].decode(), slugs[0].decode(), header['dimensions']


def package(previous, layers, destination, survey, expected, bridge_report=None):
    changes = {}
    for name in EDITABLE:
        path = layers / name
        if path.is_file():
            changes[name] = path.read_bytes()
    assert changes, layers

    old_content = sha256()
    new_content = sha256()
    with ZipFile(previous) as source:
        if bridge_report is not None:
            report = json.loads(bridge_report.read_text(encoding='utf-8'))
            assert report['map_id'] == MAP_ID
            for name, digest in report['old_height'].items():
                assert sha256(source.read(name)).hexdigest() == digest, name
                assert sha256(changes[name]).hexdigest() == report['new_height'][name], name
            changes['project.json'] = compensated_project(source.read('project.json'), report)
        manifest = source.read('manifest.json')
        identity = json.loads(manifest)
        assert identity['id'] == MAP_ID and identity['contentHash'] == expected, previous
        project_size = len(changes.get('project.json', b'')) or source.getinfo('project.json').file_size
        for name in source.namelist()[1:]:
            original = source.read(name)
            old_content.update(original)
            replacement = changes.get(name, original)
            if name != 'project.json':
                assert len(replacement) == len(original), name
            elif name in changes:
                before = project_identity(original)
                after = project_identity(replacement)
                assert before == after and before[0] == MAP_ID
            new_content.update(replacement)
    assert old_content.hexdigest() == expected
    new_hash = new_content.hexdigest()
    assert expected != new_hash and manifest.count(expected.encode()) == 1
    manifest = manifest.replace(expected.encode(), new_hash.encode())

    overlay = destination / 'earthwork' / f'{survey}.zip'
    overlay.parent.mkdir(parents=True, exist_ok=True)
    with ZipFile(overlay, 'w', ZIP_DEFLATED, compresslevel=8) as output:
        output.writestr('manifest.json', manifest)
        for name, data in changes.items():
            output.writestr(name, data)
    patch_hash = sha256(overlay.read_bytes()).hexdigest()
    return new_hash, sha256(manifest).hexdigest(), len(manifest), project_size, patch_hash


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('original', type=Path, help='Verified original-survey v0.2.73 Earthwork map.')
    parser.add_argument('alternate', type=Path, help='Verified alternate-survey v0.2.73 Earthwork map.')
    parser.add_argument('layers', type=Path, help='Subfolders named original and alternate, each with the replacement archive members.')
    parser.add_argument('source', type=Path, help='Launcher Go source folder.')
    parser.add_argument('--bridge-reports', type=Path, help='Folder containing the surveyed legacy-original.json and legacy-alternate.json marker changes.')
    args = parser.parse_args()

    revisions = ['// Code generated by Composition/earthwork_terrain_update.py. DO NOT EDIT.',
                 'package main', '', 'var refinedEarthworkRevisions = [...]railwayMapRevision{']
    checksums = ['var earthworkUpdateChecksums = [...]string{']
    for (survey, expected), previous, mode in zip(SURVEYS, (args.original, args.alternate), ('original', 'alternate')):
        report = args.bridge_reports / f'legacy-{mode}.json' if args.bridge_reports else None
        content, manifest, manifest_size, project_size, archive = package(previous, args.layers / mode, args.source, survey, expected, report)
        revisions.extend(('\t{', f'\t\tcontentHash: "{content}",', f'\t\tmetaHash: "{manifest}",',
                          f'\t\tmanifestSize: {manifest_size},', f'\t\tprojectSize: {project_size},', '\t},'))
        checksums.append(f'\t"{archive}",')
        print(f'{mode}: {content} ({archive})')
    source = '\n'.join((*revisions, '}', '', *checksums, '}', ''))
    (args.source / 'earthwork_revisions.go').write_text(source, encoding='utf-8')


if __name__ == '__main__':
    main()
