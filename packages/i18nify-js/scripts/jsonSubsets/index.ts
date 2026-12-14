import transformFormatterConfig from './phoneNumber/transformFormatterConfig';
import transformRegexConfig from './phoneNumber/transformRegexConfig';
import transformCurrencyConfig from './currency/transformCurrencyConfig';
import generateSubdivisionsAvs from './geo/transformSubdivisionsAvs';
import generateMetadataAvs from './geo/transformMetadataAvs';
import createModuleSubsetFile from './createFile';

createModuleSubsetFile(transformFormatterConfig());
createModuleSubsetFile(transformRegexConfig());
createModuleSubsetFile(transformCurrencyConfig());
generateSubdivisionsAvs();
generateMetadataAvs();
