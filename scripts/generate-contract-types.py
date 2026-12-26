#!/usr/bin/env python3
"""Generate the supported wire DTOs from the executable OpenAPI schema."""
import json
from pathlib import Path
import sys
root=Path(__file__).resolve().parents[1]
spec=json.loads((root/'contracts/openapi/wolly.v1.json').read_text())
def ts(schema):
    if 'anyOf' in schema:return ' | '.join(ts(s) for s in schema['anyOf'])
    if schema.get('type')=='null':return 'null'
    if '$ref' in schema:return schema['$ref'].rsplit('/',1)[1]
    if 'const' in schema:return json.dumps(schema['const'])
    kind=schema.get('type')
    if kind=='array':return f"Array<{ts(schema['items'])}>"
    if kind=='object':
        required=schema.get('required',[])
        return '{ '+ '; '.join(f'{k}{"" if k in required else "?"}: {ts(v)}' for k,v in schema.get('properties',{}).items())+' }'
    if kind in ['string','boolean']:return kind
    if kind in ['integer','number']:return 'number'
    raise ValueError(f'Unsupported schema must be implemented deliberately: {schema}')
output='// Generated from contracts/openapi/wolly.v1.json. Do not edit.\n'+'\n'.join(f'export type {name} = {ts(value)};' for name,value in spec['components']['schemas'].items())+'\n'
target=root/'packages/api-client/src/generated.ts'
if '--check' in sys.argv:
    if not target.exists() or target.read_text()!=output:raise SystemExit('Contract types drifted. Run npm run contracts:generate.')
else:target.write_text(output)

# Mobile wire DTOs for the publishing contract, independent of web/frontend storage.
# Native publishing/reading UI is not enabled by generating these types.
def nullable(s):return 'anyOf' in s

def dart_type(s):
    if nullable(s):return dart_type(next(x for x in s['anyOf'] if x.get('type')!='null'))+'?'
    if '$ref' in s:return s['$ref'].rsplit('/',1)[1]
    kind=s.get('type')
    if kind=='array':return 'List<'+dart_type(s['items'])+'>'
    return {'string':'String','integer':'int','number':'num','boolean':'bool'}[kind]
def dart_read(s,v):
    if nullable(s):return f'{v} == null ? null : '+dart_read(next(x for x in s['anyOf'] if x.get('type')!='null'),v)
    if '$ref' in s:return dart_type(s)+'.fromJson(_object('+v+'))'
    if s.get('type')=='array':return '_list('+v+').map((item) => '+dart_read(s['items'],'item')+').toList()'
    return {'string':'_string','integer':'_integer','number':'_number','boolean':'_boolean'}[s['type']]+'('+v+')'
def dart_write(s,v):
    if nullable(s):return v+'?.toJson()' if '$ref' in s['anyOf'][0] else v
    if '$ref' in s:return v+'.toJson()'
    if s.get('type')=='array':return v+'.map((item) => '+dart_write(s['items'],'item')+').toList()'
    return v
parts=['// Generated from contracts/openapi/wolly.v1.json. Do not edit.\n',
'''Map<String, dynamic> _object(Object? v) { if (v is Map<String, dynamic>) return v; throw const FormatException('Expected an object'); }
List<dynamic> _list(Object? v) { if (v is List) return v; throw const FormatException('Expected an array'); }
String _string(Object? v) { if (v is String) return v; throw const FormatException('Expected a string'); }
int _integer(Object? v) { if (v is int) return v; throw const FormatException('Expected an integer'); }
bool _boolean(Object? v) { if (v is bool) return v; throw const FormatException('Expected a boolean'); }
Object? _get(Map<String, dynamic> v, String key) { if (!v.containsKey(key)) throw FormatException('Missing $key'); return v[key]; }
''']
for name,s in spec['components']['schemas'].items():
    if not name.startswith(('Publishing','Reader','Folio')):continue
    fields=s['properties']
    parts.append('class '+name+' {\n'+''.join('  final '+dart_type(v)+('?' if k not in s.get('required',[]) and not nullable(v) else '')+' '+k+';\n' for k,v in fields.items()))
    parts.append('  const '+name+'({'+', '.join(('required ' if k in s.get('required',[]) else '')+'this.'+k for k in fields)+'});\n')
    parts.append('  factory '+name+'.fromJson(Map<String,dynamic> json) => '+name+'('+', '.join(k+': '+(dart_read(v,"_get(json, '"+k+"')") if k in s.get('required',[]) else "json['"+k+"'] == null ? null : "+dart_read(v,"json['"+k+"']")) for k,v in fields.items())+');\n')
    parts.append("  Map<String,dynamic> toJson() => {"+', '.join(('if ('+k+' != null) ' if k not in s.get('required',[]) else '')+"'"+k+"': "+dart_write(v,k+('!' if k not in s.get('required',[]) and v.get('type')=='array' else '')) for k,v in fields.items())+'};\n}\n')
mobile='\n'.join(parts)
target=root/'apps/reader/lib/core/api/publishing_models.dart'
if '--check' in sys.argv:
    if not target.exists() or target.read_text()!=mobile:raise SystemExit('Mobile contract types drifted. Run npm run contracts:generate.')
else:target.write_text(mobile)

wire_schemas={k:v for k,v in spec['components']['schemas'].items() if k.startswith(('Publishing','Reader','Folio'))}
wire='// Generated from the executable OpenAPI contract. Do not edit.\nexport const productSchemas = '+json.dumps(wire_schemas,separators=(',',':'))+' as const;\n'
target=root/'packages/api-client/src/product-schemas.ts'
if '--check' in sys.argv:
    if not target.exists() or target.read_text()!=wire:raise SystemExit('Product runtime schemas drifted. Run npm run contracts:generate.')
else:target.write_text(wire)
