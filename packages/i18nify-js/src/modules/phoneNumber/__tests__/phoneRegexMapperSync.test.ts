import PHONE_REGEX_MAPPER from '../data/phoneRegexMapper.json';
import COUNTRY_TELE_DATA from '#/i18nify-data/phone-number/country-code-to-phone-number/data.json';
import { isValidPhoneNumber } from '../index';
import { CountryCodeType } from '../../types';

// `yarn build` runs `generate:jsonSubsets` (prebuild), which rewrites phoneRegexMapper.json from
// i18nify-data. A regex fixed only in the mapper is lost in the published package, which is how
// 1.13.0 shipped the old IN regex. Keep the two the same.
describe('phoneRegexMapper.json matches i18nify-data', () => {
  const countryData = COUNTRY_TELE_DATA.country_tele_information as Record<
    string,
    { regex: string }
  >;

  it('has the same regex for every country as the data the build generates it from', () => {
    const mismatches = Object.keys(countryData).filter(
      (country) =>
        (PHONE_REGEX_MAPPER as Record<string, string>)[country] !==
        countryData[country].regex,
    );

    expect(mismatches).toEqual([]);
  });

  it('has the same countries', () => {
    expect(Object.keys(PHONE_REGEX_MAPPER).sort()).toEqual(
      Object.keys(countryData).sort(),
    );
  });
});

describe('isValidPhoneNumber for IN', () => {
  it.each(['1234567890', '+911234567890', '5123456789', '12345678901'])(
    'rejects %s, which does not start with 6-9',
    (phoneNumber) => {
      expect(isValidPhoneNumber(phoneNumber, 'IN' as CountryCodeType)).toBe(
        false,
      );
    },
  );

  it.each(['7394926646', '+917394926646', '9999999999', '09876543210'])(
    'accepts %s',
    (phoneNumber) => {
      expect(isValidPhoneNumber(phoneNumber, 'IN' as CountryCodeType)).toBe(
        true,
      );
    },
  );
});
