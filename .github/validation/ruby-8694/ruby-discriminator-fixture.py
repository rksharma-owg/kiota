import json
from pathlib import Path
import sys

base_ref = '#/components/schemas/Entity'
base = {'type': 'object', 'properties': {'@odata.type': {'type': 'string'}}}
mapping = {}
base['discriminator'] = {'propertyName': '@odata.type', 'mapping': mapping}
schemas = {'Entity': base}
for index in range(3000):
    name = f'Child{index:04}'
    mapping[f'#test.{name.lower()}'] = f'#/components/schemas/{name}'
    schemas[name] = {'allOf': [{'$ref': base_ref}, {
        'type': 'object', 'properties': {'marker': {'type': 'string'}},
    }]}
response = {'description': 'Entity', 'content': {'application/json': {'schema': {'$ref': base_ref}}}}
spec = {
    'openapi': '3.0.3',
    'info': {'title': 'Large discriminator', 'version': '1.0.0'},
    'servers': [{'url': 'https://example.invalid'}],
    'paths': {'/entities': {'get': {'responses': {'200': response}}}},
    'components': {'schemas': schemas},
}
Path(sys.argv[1]).write_text(json.dumps(spec))
