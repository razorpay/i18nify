import * as path from 'path';
import {
  fileExists,
  getDataFiles,
  validateWithProto,
  getPackagesToValidate,
  validateDataRules,
  PACKAGE_CONFIGS,
} from './dataValidate';

const TEST_DIR = path.join(__dirname, '../i18nify-data');
const FIXTURES_DIR = path.join(__dirname, '__fixtures__');

describe('dataValidate', () => {
  describe('fileExists', () => {
    test('returns true for existing file', () => {
      expect(fileExists(path.join(TEST_DIR, 'currency/data.json'))).toBe(true);
    });

    test('returns false for non-existing file', () => {
      expect(fileExists(path.join(TEST_DIR, 'nonexistent.json'))).toBe(false);
    });
  });

  describe('getDataFiles', () => {
    test('returns single data.json for single pattern', () => {
      const files = getDataFiles('currency', 'single', TEST_DIR);
      expect(files).toHaveLength(1);
      expect(files[0]).toContain('data.json');
    });

    test('returns multiple json files for multiple pattern', () => {
      const files = getDataFiles('country/subdivisions', 'multiple', TEST_DIR);
      expect(files.length).toBeGreaterThan(1);
      expect(files.some((f) => f.includes('IN.json'))).toBe(true);
    });

    test('returns empty array for non-existing directory', () => {
      const files = getDataFiles('nonexistent', 'single', TEST_DIR);
      expect(files).toHaveLength(0);
    });
  });

  describe('getPackagesToValidate', () => {
    test('identifies correct packages from changed files', () => {
      const changedFiles = [
        'i18nify-data/currency/data.json',
        'i18nify-data/bankcodes/IN.json',
      ];
      const packages = getPackagesToValidate(changedFiles);
      expect(packages.has('currency')).toBe(true);
      expect(packages.has('bankcodes')).toBe(true);
      expect(packages.size).toBe(2);
    });

    test('returns empty set for unrelated files', () => {
      const changedFiles = ['packages/i18nify-go/main.go', 'README.md'];
      const packages = getPackagesToValidate(changedFiles);
      expect(packages.size).toBe(0);
    });

    test('deduplicates packages', () => {
      const changedFiles = [
        'i18nify-data/currency/data.json',
        'i18nify-data/currency/proto/currency.proto',
      ];
      const packages = getPackagesToValidate(changedFiles);
      expect(packages.size).toBe(1);
      expect(packages.has('currency')).toBe(true);
    });

    test('attributes a nested package to itself, not its parent', () => {
      const nested = getPackagesToValidate([
        'i18nify-data/bankcodes/network-codes/MY.json',
        'i18nify-data/bankcodes/network-codes/proto/bank_network_codes.proto',
      ]);
      expect([...nested]).toEqual(['bankcodes/network-codes']);

      const both = getPackagesToValidate([
        'i18nify-data/bankcodes/MY.json',
        'i18nify-data/bankcodes/network-codes/MY.json',
      ]);
      expect(both).toEqual(new Set(['bankcodes', 'bankcodes/network-codes']));
    });

    test('identifies business entity files', () => {
      const changedFiles = [
        'i18nify-data/business_entity/data.json',
        'i18nify-data/business_entity/proto/business_entity.proto',
      ];
      const packages = getPackagesToValidate(changedFiles);
      expect(packages.size).toBe(1);
      expect(packages.has('business_entity')).toBe(true);
    });

    test('identifies identity types files', () => {
      const changedFiles = [
        'i18nify-data/identity_types/data.json',
        'i18nify-data/identity_types/proto/identity_types.proto',
      ];
      const packages = getPackagesToValidate(changedFiles);
      expect(packages.size).toBe(1);
      expect(packages.has('identity_types')).toBe(true);
    });

    test('canonical subdivisions files still route to the subdivisions package (backward compatible)', () => {
      const changedFiles = [
        'i18nify-data/country/subdivisions/IN.json',
        'i18nify-data/country/subdivisions/US.json',
      ];
      const packages = getPackagesToValidate(changedFiles);
      expect(packages.has('country/subdivisions')).toBe(true);
      expect(packages.has('country/subdivisions-avs')).toBe(false);
      expect(packages.size).toBe(1);
    });

    test('routes subdivisions-avs files to the subdivisions-avs package only', () => {
      const changedFiles = [
        'i18nify-data/country/subdivisions-avs/IN.json',
        'i18nify-data/country/subdivisions-avs/US.json',
      ];
      const packages = getPackagesToValidate(changedFiles);
      expect(packages.has('country/subdivisions-avs')).toBe(true);
      // Path-segment routing keeps `-avs` files out of the `subdivisions` package.
      expect(packages.has('country/subdivisions')).toBe(false);
      expect(packages.size).toBe(1);
    });

    test('keeps subdivisions and subdivisions-avs packages distinct', () => {
      const changedFiles = [
        'i18nify-data/country/subdivisions/IN.json',
        'i18nify-data/country/subdivisions-avs/IN.json',
      ];
      const packages = getPackagesToValidate(changedFiles);
      expect(packages.has('country/subdivisions')).toBe(true);
      expect(packages.has('country/subdivisions-avs')).toBe(true);
      expect(packages.size).toBe(2);
    });

    test('routes the metadata-avs file to the metadata-avs package only', () => {
      const changedFiles = ['i18nify-data/country/metadata-avs.json'];
      const packages = getPackagesToValidate(changedFiles);
      expect(packages.has('country/metadata-avs')).toBe(true);
      // Must NOT be attributed to the canonical metadata package.
      expect(packages.has('country/metadata')).toBe(false);
      expect(packages.size).toBe(1);
    });

    test('canonical metadata/data.json still routes to the metadata package only (backward compatible)', () => {
      const changedFiles = ['i18nify-data/country/metadata/data.json'];
      const packages = getPackagesToValidate(changedFiles);
      expect(packages.has('country/metadata')).toBe(true);
      expect(packages.has('country/metadata-avs')).toBe(false);
      expect(packages.size).toBe(1);
    });
  });

  describe('validateWithProto', () => {
    const fixtureProto = path.join(
      FIXTURES_DIR,
      'test-package/proto/test.proto',
    );
    const validData = path.join(FIXTURES_DIR, 'test-package/valid-data.json');
    const invalidData = path.join(
      FIXTURES_DIR,
      'test-package/invalid-data.json',
    );

    test('validates correct data successfully', async () => {
      const result = await validateWithProto(
        fixtureProto,
        'TestData',
        validData,
      );
      expect(result.valid).toBe(true);
      expect(result.error).toBeUndefined();
    });

    test('fails validation for invalid data', async () => {
      const result = await validateWithProto(
        fixtureProto,
        'TestData',
        invalidData,
      );
      expect(result.valid).toBe(false);
      expect(result.error).toBeDefined();
    });

    test('fails for non-existing proto file', async () => {
      const result = await validateWithProto(
        '/nonexistent.proto',
        'TestData',
        validData,
      );
      expect(result.valid).toBe(false);
      expect(result.error).toBeDefined();
    });

    test('fails for non-existing data file', async () => {
      const result = await validateWithProto(
        fixtureProto,
        'TestData',
        '/nonexistent.json',
      );
      expect(result.valid).toBe(false);
      expect(result.error).toBeDefined();
    });
  });

  describe('PACKAGE_CONFIGS', () => {
    test('all configs have required fields', () => {
      for (const config of Object.values(PACKAGE_CONFIGS)) {
        expect(config.protoPath).toBeDefined();
        expect(config.dataPattern).toMatch(/^(single|multiple)$/);
        expect(config.rootMessageName).toBeDefined();
      }
    });

    test('all proto files exist', () => {
      for (const config of Object.values(PACKAGE_CONFIGS)) {
        expect(fileExists(config.protoPath)).toBe(true);
      }
    });
  });

  describe('validateDataRules', () => {
    test('passes packages without rules', () => {
      expect(
        validateDataRules(
          'currency',
          path.join(TEST_DIR, 'currency/data.json'),
        ),
      ).toEqual({ valid: true });
    });

    test('fails identity types without a regex', () => {
      const result = validateDataRules(
        'identity_types',
        path.join(FIXTURES_DIR, 'identity_types/missing-regex.json'),
      );
      expect(result.valid).toBe(false);
      expect(result.error).toBe(
        'XA/passport: regex is required; XB/passport: regex is required',
      );
    });
  });

  describe('Integration: Real data validation', () => {
    test('currency/data.json validates', async () => {
      const result = await validateWithProto(
        PACKAGE_CONFIGS['currency'].protoPath,
        PACKAGE_CONFIGS['currency'].rootMessageName,
        path.join(TEST_DIR, 'currency/data.json'),
      );
      expect(result.valid).toBe(true);
    });

    test('country/subdivisions/IN.json validates', async () => {
      const result = await validateWithProto(
        PACKAGE_CONFIGS['country/subdivisions'].protoPath,
        PACKAGE_CONFIGS['country/subdivisions'].rootMessageName,
        path.join(TEST_DIR, 'country/subdivisions/IN.json'),
      );
      expect(result.valid).toBe(true);
    });

    test('country/subdivisions-avs/IN.json validates', async () => {
      const result = await validateWithProto(
        PACKAGE_CONFIGS['country/subdivisions-avs'].protoPath,
        PACKAGE_CONFIGS['country/subdivisions-avs'].rootMessageName,
        path.join(TEST_DIR, 'country/subdivisions-avs/IN.json'),
      );
      expect(result.valid).toBe(true);
    });

    test('country/subdivisions-avs/US.json validates', async () => {
      const result = await validateWithProto(
        PACKAGE_CONFIGS['country/subdivisions-avs'].protoPath,
        PACKAGE_CONFIGS['country/subdivisions-avs'].rootMessageName,
        path.join(TEST_DIR, 'country/subdivisions-avs/US.json'),
      );
      expect(result.valid).toBe(true);
    });

    test('country/metadata-avs.json validates', async () => {
      const result = await validateWithProto(
        PACKAGE_CONFIGS['country/metadata-avs'].protoPath,
        PACKAGE_CONFIGS['country/metadata-avs'].rootMessageName,
        path.join(TEST_DIR, 'country/metadata-avs.json'),
      );
      expect(result.valid).toBe(true);
    });

    test('business_entity/data.json validates', async () => {
      const result = await validateWithProto(
        PACKAGE_CONFIGS.business_entity.protoPath,
        PACKAGE_CONFIGS.business_entity.rootMessageName,
        path.join(TEST_DIR, 'business_entity/data.json'),
      );
      expect(result.valid).toBe(true);
    });

    test('identity_types/data.json validates', async () => {
      const result = await validateWithProto(
        PACKAGE_CONFIGS.identity_types.protoPath,
        PACKAGE_CONFIGS.identity_types.rootMessageName,
        path.join(TEST_DIR, 'identity_types/data.json'),
      );
      expect(result.valid).toBe(true);
    });

    test('identity_types/data.json has a regex for every type', () => {
      const result = validateDataRules(
        'identity_types',
        path.join(TEST_DIR, 'identity_types/data.json'),
      );
      expect(result).toEqual({ valid: true });
    });

    test('bankcodes/network-codes/MY.json validates', async () => {
      const config = PACKAGE_CONFIGS['bankcodes/network-codes'];
      const file = path.join(TEST_DIR, 'bankcodes/network-codes/MY.json');
      const result = await validateWithProto(
        config.protoPath,
        config.rootMessageName,
        file,
      );
      expect(result.valid).toBe(true);
      expect(validateDataRules('bankcodes/network-codes', file)).toEqual({
        valid: true,
      });
    });

    test('bankcodes data files do not include the nested network-codes files', () => {
      const files = getDataFiles('bankcodes', 'multiple');
      expect(files.length).toBeGreaterThan(0);
      for (const f of files) {
        expect(f).not.toContain('network-codes');
      }
    });
  });
});
