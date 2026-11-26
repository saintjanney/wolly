import { productSchemas } from './product-schemas.ts';
import { ApiError } from './errors.ts';
type Schema = {
    type?: string;
    const?: unknown;
    enum?: readonly unknown[];
    $ref?: string;
    anyOf?: readonly Schema[];
    items?: Schema;
    required?: readonly string[];
    properties?: Record<string, Schema>;
};
const schemas: Record<string, Schema> = productSchemas;
function matches(schema: Schema, value: unknown): boolean {
    if (schema.anyOf)
        return schema.anyOf.some(s => matches(s, value));
    if (schema.$ref) {
        const target = schemas[schema.$ref.split('/').at(-1)!];
        return !!target && matches(target, value);
    }
    if ('const' in schema && schema.const !== value)
        return false;
    if (schema.enum && !schema.enum.includes(value))
        return false;
    switch (schema.type) {
        case 'null': return value === null;
        case 'string': return typeof value === 'string';
        case 'boolean': return typeof value === 'boolean';
        case 'integer': return typeof value === 'number' && Number.isSafeInteger(value);
        case 'number': return typeof value === 'number' && Number.isFinite(value);
        case 'array': return Array.isArray(value) && value.every(v => matches(schema.items!, v));
        case 'object':
            if (!value || typeof value !== 'object' || Array.isArray(value))
                return false;
            const object = value as Record<string, unknown>;
            return (schema.required ?? []).every(k => k in object) && Object.entries(schema.properties ?? {}).every(([k, s]) => !(k in object) || matches(s, object[k]));
        default: return false;
    }
}
export function validateProduct(name: string, value: unknown): void { const array = name.endsWith('[]'); const schema = schemas[array ? name.slice(0, -2) : name]; if (!schema || !(array ? Array.isArray(value) && value.every(v => matches(schema, v)) : matches(schema, value)))
    throw new ApiError(502, 'invalid_response', 'Wolly returned an invalid product response. Please retry.'); }
