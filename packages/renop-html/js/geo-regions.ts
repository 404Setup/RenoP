/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

export interface GeoSelectOption {
    value: string;
    label: string;
    keywords?: string;
}

export interface GeoParentMatch {
    country?: string;
    region?: string;
    city?: string;
}

export type GeoTranslateFn = (key: string) => string;

type CitySpec = string | readonly [string, readonly string[]];
type RegionMap = Record<string, readonly CitySpec[]>;

const ALL_COUNTRY_CODES: readonly string[] = [
    'AD', 'AE', 'AF', 'AG', 'AI', 'AL', 'AM', 'AO', 'AQ', 'AR', 'AS', 'AT', 'AU', 'AW', 'AX', 'AZ',
    'BA', 'BB', 'BD', 'BE', 'BF', 'BG', 'BH', 'BI', 'BJ', 'BL', 'BM', 'BN', 'BO', 'BQ', 'BR', 'BS',
    'BT', 'BV', 'BW', 'BY', 'BZ', 'CA', 'CC', 'CD', 'CF', 'CG', 'CH', 'CI', 'CK', 'CL', 'CM', 'CN',
    'CO', 'CR', 'CU', 'CV', 'CW', 'CX', 'CY', 'CZ', 'DE', 'DJ', 'DK', 'DM', 'DO', 'DZ', 'EC', 'EE',
    'EG', 'EH', 'ER', 'ES', 'ET', 'FI', 'FJ', 'FK', 'FM', 'FO', 'FR', 'GA', 'GB', 'GD', 'GE', 'GF',
    'GG', 'GH', 'GI', 'GL', 'GM', 'GN', 'GP', 'GQ', 'GR', 'GS', 'GT', 'GU', 'GW', 'GY', 'HK', 'HM',
    'HN', 'HR', 'HT', 'HU', 'ID', 'IE', 'IL', 'IM', 'IN', 'IO', 'IQ', 'IR', 'IS', 'IT', 'JE', 'JM',
    'JO', 'JP', 'KE', 'KG', 'KH', 'KI', 'KM', 'KN', 'KP', 'KR', 'KW', 'KY', 'KZ', 'LA', 'LB', 'LC',
    'LI', 'LK', 'LR', 'LS', 'LT', 'LU', 'LV', 'LY', 'MA', 'MC', 'MD', 'ME', 'MF', 'MG', 'MH', 'MK',
    'ML', 'MM', 'MN', 'MO', 'MP', 'MQ', 'MR', 'MS', 'MT', 'MU', 'MV', 'MW', 'MX', 'MY', 'MZ', 'NA',
    'NC', 'NE', 'NF', 'NG', 'NI', 'NL', 'NO', 'NP', 'NR', 'NU', 'NZ', 'OM', 'PA', 'PE', 'PF', 'PG',
    'PH', 'PK', 'PL', 'PM', 'PN', 'PR', 'PS', 'PT', 'PW', 'PY', 'QA', 'RE', 'RO', 'RS', 'RU', 'RW',
    'SA', 'SB', 'SC', 'SD', 'SE', 'SG', 'SH', 'SI', 'SJ', 'SK', 'SL', 'SM', 'SN', 'SO', 'SR', 'SS',
    'ST', 'SV', 'SX', 'SY', 'SZ', 'TC', 'TD', 'TF', 'TG', 'TH', 'TJ', 'TK', 'TL', 'TM', 'TN', 'TO',
    'TR', 'TT', 'TV', 'TW', 'TZ', 'UA', 'UG', 'UM', 'US', 'UY', 'UZ', 'VA', 'VC', 'VE', 'VG', 'VI',
    'VN', 'VU', 'WF', 'WS', 'XK', 'YE', 'YT', 'ZA', 'ZM', 'ZW',
];

export const GEO_HIERARCHY: Record<string, RegionMap> = {
    AD: {Andorra: ['Andorra la Vella', 'Escaldes-Engordany', 'Encamp']},
    AE: {
        'Abu Dhabi': ['Abu Dhabi', 'Al Ain', 'Madinat Zayed'],
        Ajman: ['Ajman'],
        Dubai: [['Dubai', ['Bur Dubai', 'Business Bay', 'Deira', 'Downtown Dubai', 'Dubai Marina', 'Jumeirah', 'Jebel Ali']]],
        Fujairah: ['Fujairah'],
        'Ras Al Khaimah': ['Ras Al Khaimah'],
        Sharjah: ['Sharjah'],
        'Umm Al Quwain': ['Umm Al Quwain'],
    },
    AF: {Balkh: ['Mazar-i-Sharif'], Herat: ['Herat'], Kabul: ['Kabul'], Kandahar: ['Kandahar'], Nangarhar: ['Jalalabad']},
    AL: {Durrës: ['Durrës'], Shkodër: ['Shkodër'], Tirana: ['Tirana'], Vlorë: ['Vlorë']},
    AM: {Kotayk: ['Abovyan'], Shirak: ['Gyumri'], Yerevan: ['Yerevan']},
    AO: {Benguela: ['Benguela', 'Lobito'], Huambo: ['Huambo'], Luanda: ['Luanda']},
    AR: {
        'Buenos Aires': [['Buenos Aires', ['Belgrano', 'Microcentro', 'Palermo', 'Puerto Madero', 'Recoleta']], 'La Plata', 'Mar del Plata', 'Bahía Blanca'],
        Córdoba: ['Córdoba', 'Río Cuarto'],
        Mendoza: ['Mendoza'],
        Neuquén: ['Neuquén'],
        Salta: ['Salta'],
        'Santa Fe': ['Rosario', 'Santa Fe'],
        Tucumán: ['San Miguel de Tucumán'],
    },
    AT: {
        Burgenland: ['Eisenstadt'],
        Carinthia: ['Klagenfurt', 'Villach'],
        'Lower Austria': ['Sankt Pölten', 'Wiener Neustadt'],
        Salzburg: ['Salzburg'],
        Styria: ['Graz'],
        Tyrol: ['Innsbruck'],
        'Upper Austria': ['Linz', 'Wels'],
        Vienna: [['Vienna', ['Donaustadt', 'Favoriten', 'Innere Stadt', 'Leopoldstadt', 'Neubau']]],
        Vorarlberg: ['Bregenz', 'Dornbirn'],
    },
    AU: {
        'Australian Capital Territory': ['Canberra'],
        'New South Wales': [['Sydney', ['CBD', 'Chatswood', 'Parramatta', 'North Sydney', 'Surry Hills']], 'Newcastle', 'Wollongong'],
        'Northern Territory': ['Darwin', 'Alice Springs'],
        Queensland: ['Brisbane', 'Cairns', 'Gold Coast', 'Sunshine Coast', 'Townsville'],
        'South Australia': ['Adelaide'],
        Tasmania: ['Hobart', 'Launceston'],
        Victoria: [['Melbourne', ['CBD', 'Docklands', 'Fitzroy', 'Southbank']], 'Ballarat', 'Bendigo', 'Geelong'],
        'Western Australia': ['Perth', 'Fremantle', 'Mandurah'],
    },
    AZ: {Absheron: ['Sumqayit'], Baku: ['Baku'], Ganja: ['Ganja']},
    BA: {'Federation of Bosnia and Herzegovina': ['Mostar', 'Sarajevo', 'Tuzla', 'Zenica'], 'Republika Srpska': ['Banja Luka']},
    BB: {'Saint Michael': ['Bridgetown']},
    BD: {Barishal: ['Barishal'], Chattogram: ['Chattogram', "Cox's Bazar"], Dhaka: ['Dhaka', 'Gazipur', 'Narayanganj'], Khulna: ['Khulna'], Rajshahi: ['Rajshahi'], Sylhet: ['Sylhet']},
    BE: {
        Brussels: [['Brussels', ['Anderlecht', 'Brussels-City', 'Etterbeek', 'Ixelles', 'Schaerbeek', 'Uccle']]],
        Flanders: ['Antwerp', 'Bruges', 'Ghent', 'Hasselt', 'Leuven', 'Mechelen'],
        Wallonia: ['Charleroi', 'Liège', 'Mons', 'Namur'],
    },
    BF: {Centre: ['Ouagadougou'], 'Hauts-Bassins': ['Bobo-Dioulasso']},
    BG: {Burgas: ['Burgas'], Plovdiv: ['Plovdiv'], Sofia: ['Sofia'], Varna: ['Varna']},
    BH: {Capital: ['Manama'], Muharraq: ['Muharraq']},
    BI: {'Bujumbura Mairie': ['Bujumbura']},
    BJ: {Littoral: ['Cotonou'], Ouémé: ['Porto-Novo']},
    BN: {'Brunei-Muara': ['Bandar Seri Begawan']},
    BO: {'La Paz': ['La Paz', 'El Alto'], Cochabamba: ['Cochabamba'], 'Santa Cruz': ['Santa Cruz de la Sierra']},
    BR: {
        Bahia: ['Salvador', 'Feira de Santana'],
        Ceará: ['Fortaleza'],
        'Federal District': ['Brasília'],
        Goiás: ['Goiânia'],
        'Minas Gerais': ['Belo Horizonte', 'Uberlândia'],
        Pará: ['Belém'],
        Paraná: ['Curitiba', 'Londrina'],
        Pernambuco: ['Recife'],
        'Rio de Janeiro': [['Rio de Janeiro', ['Barra da Tijuca', 'Botafogo', 'Centro', 'Copacabana', 'Ipanema']], 'Niterói'],
        'Rio Grande do Sul': ['Porto Alegre', 'Caxias do Sul'],
        'Santa Catarina': ['Florianópolis', 'Joinville'],
        'São Paulo': [['São Paulo', ['Centro', 'Itaim Bibi', 'Moema', 'Pinheiros', 'Vila Mariana']], 'Campinas', 'Guarulhos', 'Santos', 'São Bernardo do Campo'],
    },
    BS: {'New Providence': ['Nassau']},
    BT: {Thimphu: ['Thimphu']},
    BW: {'South-East': ['Gaborone'], 'North-East': ['Francistown']},
    BY: {Brest: ['Brest'], Gomel: ['Gomel'], Grodno: ['Grodno'], Minsk: ['Minsk'], Vitebsk: ['Vitebsk']},
    BZ: {Belize: ['Belize City'], Cayo: ['Belmopan']},
    CA: {
        Alberta: ['Calgary', 'Edmonton', 'Red Deer'],
        'British Columbia': [['Vancouver', ['Burnaby', 'Downtown', 'Richmond', 'Surrey']], 'Kelowna', 'Victoria'],
        Manitoba: ['Winnipeg'],
        'New Brunswick': ['Fredericton', 'Moncton', 'Saint John'],
        'Newfoundland and Labrador': ["St. John's"],
        'Northwest Territories': ['Yellowknife'],
        'Nova Scotia': ['Halifax'],
        Nunavut: ['Iqaluit'],
        Ontario: [['Toronto', ['Downtown', 'Etobicoke', 'North York', 'Scarborough']], 'Hamilton', 'Kingston', 'London', 'Markham', 'Mississauga', 'Ottawa', 'Waterloo'],
        'Prince Edward Island': ['Charlottetown'],
        Quebec: [['Montreal', ['Downtown', 'Plateau-Mont-Royal', 'Ville-Marie', 'Westmount']], 'Gatineau', 'Laval', 'Quebec City', 'Sherbrooke'],
        Saskatchewan: ['Regina', 'Saskatoon'],
        Yukon: ['Whitehorse'],
    },
    CD: {HautKatanga: ['Lubumbashi'], Kinshasa: ['Kinshasa'], 'North Kivu': ['Goma']},
    CG: {Brazzaville: ['Brazzaville'], 'Pointe-Noire': ['Pointe-Noire']},
    CH: {
        Aargau: ['Aarau'],
        Basel: ['Basel'],
        Bern: ['Bern', 'Biel/Bienne', 'Thun'],
        Geneva: ['Geneva'],
        Lucerne: ['Lucerne'],
        'St. Gallen': ['St. Gallen'],
        Ticino: ['Lugano', 'Bellinzona'],
        Vaud: ['Lausanne', 'Montreux'],
        Zug: ['Zug'],
        Zurich: [['Zurich', ['Kreis 1', 'Kreis 4', 'Kreis 5', 'Oerlikon']], 'Winterthur'],
    },
    CI: {Abidjan: ['Abidjan'], Yamoussoukro: ['Yamoussoukro']},
    CL: {
        Antofagasta: ['Antofagasta'],
        Biobío: ['Concepción'],
        Santiago: [['Santiago', ['Las Condes', 'Providencia', 'Santiago Centro', 'Vitacura']]],
        Valparaíso: ['Valparaíso', 'Viña del Mar'],
    },
    CM: {Centre: ['Yaoundé'], Littoral: ['Douala']},
    CN: {
        Anhui: [
            ['Hefei', ['Baohe', 'Feidong', 'Feixi', 'Luyang', 'Shushan', 'Yaohai']],
            'Anqing', 'Bengbu', 'Bozhou', 'Chizhou', 'Chuzhou', 'Fuyang', 'Huaibei', 'Huainan', 'Huangshan', 'Lu\'an', 'Maanshan', 'Suzhou', 'Tongling', 'Wuhu', 'Xuancheng',
        ],
        Beijing: [
            ['Beijing', ['Changping', 'Chaoyang', 'Daxing', 'Dongcheng', 'Fangshan', 'Fengtai', 'Haidian', 'Huairou', 'Mentougou', 'Miyun', 'Pinggu', 'Shijingshan', 'Shunyi', 'Tongzhou', 'Xicheng', 'Yanqing']],
        ],
        Chongqing: [
            ['Chongqing', ['Banan', 'Beibei', 'Dadukou', 'Fuling', 'Jiangbei', 'Jiulongpo', "Nan'an", 'Shapingba', 'Wanzhou', 'Yongchuan', 'Yubei', 'Yuzhong']],
        ],
        Fujian: [
            ['Fuzhou', ['Cangshan', 'Changle', 'Gulou', "Jin'an", 'Mawei', 'Taijiang']],
            ['Quanzhou', ['Fengze', 'Jinjiang', 'Licheng', 'Luojiang', 'Nan\'an', 'Shishi']],
            ['Xiamen', ['Haicang', 'Huli', 'Jimei', 'Siming', "Tong'an", "Xiang'an"]],
            'Longyan', 'Nanping', 'Ningde', 'Putian', 'Sanming', 'Zhangzhou',
        ],
        Gansu: [['Lanzhou', ['Anning', 'Chengguan', 'Qilihe', 'Xigu']], 'Baiyin', 'Dingxi', 'Jiayuguan', 'Jinchang', 'Jiuquan', 'Longnan', 'Pingliang', 'Qingyang', 'Tianshui', 'Wuwei', 'Zhangye'],
        Guangdong: [
            ['Dongguan', ['Changan', 'Dongcheng', 'Guancheng', 'Humen', 'Nancheng', 'Songshan Lake', 'Wanjiang']],
            ['Foshan', ['Chancheng', 'Gaoming', 'Nanhai', 'Sanshui', 'Shunde']],
            ['Guangzhou', ['Baiyun', 'Conghua', 'Haizhu', 'Huadu', 'Huangpu', 'Liwan', 'Nansha', 'Panyu', 'Tianhe', 'Yuexiu', 'Zengcheng']],
            ['Huizhou', ['Boluo', 'Huicheng', 'Huidong', 'Huiyang']],
            ['Shenzhen', ["Bao'an", 'Dapeng', 'Futian', 'Guangming', 'Longgang', 'Longhua', 'Luohu', 'Nanshan', 'Pingshan', 'Yantian']],
            ['Zhongshan', ['Dongqu', 'Nanqu', 'Shiqi', 'Xiaolan', 'Xiqu']],
            ['Zhuhai', ['Doumen', 'Hengqin', 'Jinwan', 'Xiangzhou']],
            'Chaozhou', 'Heyuan', 'Jiangmen', 'Jieyang', 'Maoming', 'Meizhou', 'Qingyuan', 'Shantou', 'Shanwei', 'Shaoguan', 'Yangjiang', 'Yunfu', 'Zhanjiang', 'Zhaoqing',
        ],
        Guangxi: [
            ['Nanning', ['Jiangnan', 'Liangqing', 'Qingxiu', 'Xingning', 'Xixiangtang']],
            'Baise', 'Beihai', 'Chongzuo', 'Fangchenggang', 'Guigang', 'Guilin', 'Hechi', 'Hezhou', 'Laibin', 'Liuzhou', 'Qinzhou', 'Wuzhou', 'Yulin',
        ],
        Guizhou: [
            ['Guiyang', ['Baiyun', 'Guanshanhu', 'Huaxi', 'Nanming', 'Yunyan']],
            'Anshun', 'Bijie', 'Liupanshui', 'Tongren', 'Zunyi',
        ],
        Hainan: [
            ['Haikou', ['Longhua', 'Meilan', 'Qiongshan', 'Xiuying']],
            ['Sanya', ['Haitang', 'Jiyang', 'Tianya', 'Yazhou']],
            'Danzhou', 'Qionghai', 'Wanning', 'Wenchang',
        ],
        Hebei: [
            ['Shijiazhuang', ["Chang'an", 'Luancheng', 'Qiaoxi', 'Xinhua', 'Yuhua']],
            'Baoding', 'Cangzhou', 'Chengde', 'Handan', 'Hengshui', 'Langfang', 'Qinhuangdao', 'Tangshan', 'Xingtai', 'Zhangjiakou',
        ],
        Heilongjiang: [
            ['Harbin', ['Daoli', 'Daowai', 'Nangang', 'Pingfang', 'Songbei', 'Xiangfang']],
            'Daqing', 'Heihe', 'Jiamusi', 'Jixi', 'Mudanjiang', 'Qiqihar', 'Qitaihe', 'Shuangyashan', 'Suihua', 'Yichun',
        ],
        Henan: [
            ['Zhengzhou', ['Erqi', 'Guancheng', 'Huiji', 'Jinshui', 'Zhengdong', 'Zhongyuan']],
            'Anyang', 'Hebi', 'Jiaozuo', 'Kaifeng', 'Luohe', 'Luoyang', 'Nanyang', 'Pingdingshan', 'Puyang', 'Sanmenxia', 'Shangqiu', 'Xinxiang', 'Xinyang', 'Xuchang', 'Zhoukou', 'Zhumadian',
        ],
        Hubei: [
            ['Wuhan', ['Dongxihu', 'Hanyang', 'Hongshan', "Jiang'an", 'Jianghan', 'Jiangxia', 'Qiaokou', 'Qingshan', 'Wuchang']],
            'Ezhou', 'Huanggang', 'Huangshi', 'Jingmen', 'Jingzhou', 'Shiyan', 'Suizhou', 'Xiangyang', 'Xianning', 'Xiaogan', 'Yichang',
        ],
        Hunan: [
            ['Changsha', ['Changsha County', 'Furong', 'Kaifu', 'Tianxin', 'Wangcheng', 'Yuelu', 'Yuhua']],
            'Changde', 'Chenzhou', 'Hengyang', 'Huaihua', 'Loudi', 'Shaoyang', 'Xiangtan', 'Yiyang', 'Yongzhou', 'Yueyang', 'Zhangjiajie', 'Zhuzhou',
        ],
        'Inner Mongolia': [
            ['Hohhot', ['Huimin', 'Saihan', 'Xincheng', 'Yuquan']],
            'Baotou', 'Bayannur', 'Chifeng', 'Hulunbuir', 'Ordos', 'Tongliao', 'Ulanqab', 'Wuhai',
        ],
        Jiangsu: [
            ['Changzhou', ['Jintan', 'Tianning', 'Wujin', 'Xinbei', 'Zhonglou']],
            ['Nanjing', ['Gulou', 'Jiangning', 'Jianye', 'Lishui', 'Pukou', 'Qinhuai', 'Qixia', 'Xuanwu', 'Yuhuatai']],
            ['Nantong', ['Chongchuan', 'Haimen', 'Qidong', 'Tongzhou']],
            ['Suzhou', ['Changshu', 'Gusu', 'Huqiu', 'Kunshan', 'Taicang', 'Wujiang', 'Wuzhong', 'Xiangcheng', 'Zhangjiagang']],
            ['Wuxi', ['Binhu', 'Huishan', 'Jiangyin', 'Liangxi', 'Xinwu', 'Xishan', 'Yixing']],
            "Huai'an", 'Lianyungang', 'Suqian', 'Taizhou', 'Xuzhou', 'Yancheng', 'Yangzhou', 'Zhenjiang',
        ],
        Jiangxi: [
            ['Nanchang', ['Donghu', 'Honggutan', 'Qingshanhu', 'Qingyunpu', 'Xihu']],
            'Fuzhou', 'Ganzhou', "Ji'an", 'Jingdezhen', 'Jiujiang', 'Pingxiang', 'Shangrao', 'Xinyu', 'Yichun', 'Yingtan',
        ],
        Jilin: [
            ['Changchun', ['Chaoyang', 'Erdao', 'Jingyue', 'Kuancheng', 'Luyuan', 'Nanguan']],
            'Baicheng', 'Baishan', 'Jilin', 'Liaoyuan', 'Siping', 'Songyuan', 'Tonghua', 'Yanbian',
        ],
        Liaoning: [
            ['Dalian', ['Ganjingzi', 'Jinzhou', 'Shahekou', 'Xigang', 'Zhongshan']],
            ['Shenyang', ['Dadong', 'Heping', 'Huanggu', 'Hunnan', 'Shenhe', 'Tiexi']],
            'Anshan', 'Benxi', 'Chaoyang', 'Dandong', 'Fushun', 'Fuxin', 'Huludao', 'Jinzhou', 'Liaoyang', 'Panjin', 'Tieling', 'Yingkou',
        ],
        Ningxia: [['Yinchuan', ['Jinfeng', 'Xingqing', 'Xixia']], 'Guyuan', 'Shizuishan', 'Wuzhong', 'Zhongwei'],
        Qinghai: [['Xining', ['Chengbei', 'Chengdong', 'Chengxi', 'Chengzhong']], 'Haidong'],
        Shaanxi: [
            ["Xi'an", ['Baqiao', 'Beilin', "Chang'an", 'Lianhu', 'Weiyang', 'Xincheng', 'Yanta']],
            'Ankang', 'Baoji', 'Hanzhong', 'Shangluo', 'Tongchuan', 'Weinan', 'Xianyang', "Yan'an", 'Yulin',
        ],
        Shandong: [
            ['Jinan', ['Changqing', 'Huaiyin', 'Licheng', 'Lixia', 'Shizhong', 'Tianqiao', 'Zhangqiu']],
            ['Qingdao', ['Chengyang', 'Huangdao', 'Jimo', 'Laoshan', 'Licang', 'Shibei', 'Shinan']],
            ['Yantai', ['Fushan', 'Laishan', 'Muping', 'Zhifu']],
            'Binzhou', 'Dezhou', 'Dongying', 'Heze', 'Jining', 'Liaocheng', 'Linyi', 'Rizhao', "Tai'an", 'Weifang', 'Weihai', 'Zaozhuang', 'Zibo',
        ],
        Shanghai: [
            ['Shanghai', ['Baoshan', 'Changning', 'Chongming', 'Fengxian', 'Hongkou', 'Huangpu', 'Jiading', 'Jinshan', "Jing'an", 'Minhang', 'Pudong', 'Putuo', 'Qingpu', 'Songjiang', 'Xuhui', 'Yangpu']],
        ],
        Shanxi: [
            ['Taiyuan', ['Jiancaoping', 'Wanbailin', 'Xiaodian', 'Xinghualing', 'Yingze']],
            'Changzhi', 'Datong', 'Jincheng', 'Jinzhong', 'Linfen', 'Lüliang', 'Shuozhou', 'Xinzhou', 'Yangquan', 'Yuncheng',
        ],
        Sichuan: [
            ['Chengdu', ['Chenghua', 'Jinjiang', 'Jinniu', 'Longquanyi', 'Pidu', 'Qingyang', 'Shuangliu', 'Tianfu', 'Wenjiang', 'Wuhou', 'Xindu']],
            'Dazhou', 'Deyang', 'Guangyuan', 'Leshan', 'Luzhou', 'Meishan', 'Mianyang', 'Nanchong', 'Neijiang', 'Panzhihua', 'Suining', 'Yibin', 'Zigong', 'Ziyang',
        ],
        Tianjin: [
            ['Tianjin', ['Baodi', 'Beichen', 'Binhai', 'Dongli', 'Hebei', 'Hedong', 'Heping', 'Hexi', 'Hongqiao', 'Jinnan', 'Nankai', 'Wuqing', 'Xiqing']],
        ],
        Tibet: [['Lhasa', ['Chengguan', 'Dagze', 'Doilungdeqen']], 'Nyingchi', 'Qamdo', 'Shigatse'],
        Xinjiang: [['Urumqi', ['Saybag', 'Shuimogou', 'Tianshan', 'Xinshi']], 'Aksu', 'Hami', 'Ili', 'Karamay', 'Kashgar', 'Korla', 'Turpan'],
        Yunnan: [
            ['Kunming', ['Chenggong', 'Guandu', 'Panlong', 'Wuhua', 'Xishan']],
            'Baoshan', 'Dali', 'Honghe', 'Lijiang', 'Pu\'er', 'Qujing', 'Xishuangbanna', 'Yuxi', 'Zhaotong',
        ],
        Zhejiang: [
            ['Hangzhou', ['Binjiang', 'Fuyang', 'Gongshu', 'Linping', 'Qiantang', 'Shangcheng', 'Xiaoshan', 'Xihu', 'Yuhang']],
            ['Jiaxing', ['Haining', 'Nanhu', 'Tongxiang', 'Xiuzhou']],
            ['Ningbo', ['Beilun', 'Cixi', 'Fenghua', 'Haishu', 'Jiangbei', 'Yinzhou', 'Yuyao', 'Zhenhai']],
            ['Shaoxing', ['Keqiao', 'Shangyu', 'Yuecheng', 'Zhuji']],
            ['Wenzhou', ['Dongtou', 'Longwan', 'Lucheng', 'Ouhai', 'Ruian', 'Yueqing']],
            'Huzhou', 'Jinhua', 'Lishui', 'Quzhou', 'Taizhou', 'Zhoushan',
        ],
    },
    CO: {Antioquia: ['Medellín'], Atlántico: ['Barranquilla'], Bogotá: ['Bogotá'], Bolívar: ['Cartagena'], 'Valle del Cauca': ['Cali']},
    CR: {Alajuela: ['Alajuela'], Cartago: ['Cartago'], Heredia: ['Heredia'], 'San José': ['San José']},
    CU: {Camagüey: ['Camagüey'], Havana: ['Havana'], 'Santiago de Cuba': ['Santiago de Cuba']},
    CY: {Larnaca: ['Larnaca'], Limassol: ['Limassol'], Nicosia: ['Nicosia'], Paphos: ['Paphos']},
    CZ: {
        'Moravian-Silesian': ['Ostrava'],
        Plzeň: ['Plzeň'],
        Prague: [['Prague', ['Prague 1', 'Prague 2', 'Prague 4', 'Prague 5', 'Prague 8']]],
        'South Moravian': ['Brno'],
    },
    DE: {
        'Baden-Württemberg': [
            ['Stuttgart', ['Bad Cannstatt', 'Mitte', 'Vaihingen']],
            'Freiburg im Breisgau', 'Heidelberg', 'Heilbronn', 'Karlsruhe', 'Mannheim', 'Pforzheim', 'Reutlingen', 'Tübingen', 'Ulm',
        ],
        Bavaria: [
            ['Munich', ['Altstadt', 'Bogenhausen', 'Haidhausen', 'Maxvorstadt', 'Neuhausen', 'Schwabing', 'Sendling']],
            ['Nuremberg', ['Altstadt', 'Gostenhof', 'St. Johannis']],
            'Augsburg', 'Bamberg', 'Erlangen', 'Ingolstadt', 'Regensburg', 'Würzburg',
        ],
        Berlin: [
            ['Berlin', ['Charlottenburg', 'Friedrichshain', 'Kreuzberg', 'Mitte', 'Neukölln', 'Prenzlauer Berg', 'Schöneberg', 'Spandau', 'Steglitz', 'Tempelhof']],
        ],
        Brandenburg: ['Brandenburg an der Havel', 'Cottbus', 'Frankfurt (Oder)', 'Potsdam'],
        Bremen: ['Bremen', 'Bremerhaven'],
        Hamburg: [['Hamburg', ['Altona', 'Bergedorf', 'Eimsbüttel', 'Hamburg-Mitte', 'Hamburg-Nord', 'Harburg', 'Wandsbek']]],
        Hesse: [
            ['Frankfurt am Main', ['Bockenheim', 'Bornheim', 'Innenstadt', 'Nordend', 'Sachsenhausen', 'Westend']],
            'Darmstadt', 'Gießen', 'Kassel', 'Marburg', 'Offenbach am Main', 'Wiesbaden',
        ],
        'Lower Saxony': ['Braunschweig', 'Göttingen', 'Hanover', 'Hildesheim', 'Oldenburg', 'Osnabrück', 'Wolfsburg'],
        'Mecklenburg-Vorpommern': ['Greifswald', 'Rostock', 'Schwerin', 'Stralsund'],
        'North Rhine-Westphalia': [
            ['Cologne', ['Deutz', 'Ehrenfeld', 'Innenstadt', 'Lindenthal', 'Nippes']],
            ['Düsseldorf', ['Altstadt', 'Bilk', 'Oberkassel', 'Stadtmitte']],
            'Aachen', 'Bielefeld', 'Bochum', 'Bonn', 'Dortmund', 'Duisburg', 'Essen', 'Gelsenkirchen', 'Mönchengladbach', 'Münster', 'Paderborn', 'Wuppertal',
        ],
        'Rhineland-Palatinate': ['Kaiserslautern', 'Koblenz', 'Ludwigshafen', 'Mainz', 'Trier'],
        Saarland: ['Neunkirchen', 'Saarbrücken'],
        Saxony: ['Chemnitz', 'Dresden', 'Leipzig', 'Zwickau'],
        'Saxony-Anhalt': ['Dessau-Roßlau', 'Halle (Saale)', 'Magdeburg'],
        'Schleswig-Holstein': ['Flensburg', 'Kiel', 'Lübeck', 'Neumünster'],
        Thuringia: ['Erfurt', 'Gera', 'Jena', 'Weimar'],
    },
    DK: {
        'Capital Region': [['Copenhagen', ['Frederiksberg', 'Indre By', 'Nørrebro', 'Vesterbro', 'Østerbro']]],
        'Central Denmark': ['Aarhus', 'Randers'],
        'North Denmark': ['Aalborg'],
        'Southern Denmark': ['Esbjerg', 'Odense'],
        Zealand: ['Roskilde'],
    },
    DO: {'Distrito Nacional': ['Santo Domingo'], Santiago: ['Santiago de los Caballeros']},
    DZ: {Algiers: ['Algiers'], Constantine: ['Constantine'], Oran: ['Oran']},
    EC: {Azuay: ['Cuenca'], Guayas: ['Guayaquil'], Pichincha: ['Quito']},
    EE: {Harju: ['Tallinn'], 'Ida-Viru': ['Narva'], Pärnu: ['Pärnu'], Tartu: ['Tartu']},
    EG: {Alexandria: ['Alexandria'], Aswan: ['Aswan'], Cairo: ['Cairo', 'New Cairo'], Giza: ['Giza'], Luxor: ['Luxor']},
    ES: {
        Andalusia: ['Almería', 'Cádiz', 'Córdoba', 'Granada', 'Huelva', 'Jaén', 'Málaga', 'Seville'],
        Aragon: ['Zaragoza'],
        Asturias: ['Gijón', 'Oviedo'],
        'Balearic Islands': ['Palma'],
        'Basque Country': ['Bilbao', 'San Sebastián', 'Vitoria-Gasteiz'],
        'Canary Islands': ['Las Palmas', 'Santa Cruz de Tenerife'],
        Cantabria: ['Santander'],
        'Castilla-La Mancha': ['Albacete', 'Toledo'],
        'Castile and León': ['Burgos', 'León', 'Salamanca', 'Valladolid'],
        Catalonia: [['Barcelona', ['Ciutat Vella', 'Eixample', 'Gràcia', 'Les Corts', 'Sants-Montjuïc']], 'Girona', 'Lleida', 'Tarragona'],
        Extremadura: ['Badajoz'],
        Galicia: ['A Coruña', 'Santiago de Compostela', 'Vigo'],
        'La Rioja': ['Logroño'],
        Madrid: [['Madrid', ['Centro', 'Chamberí', 'Chamartín', 'Retiro', 'Salamanca']]],
        Murcia: ['Murcia'],
        Navarre: ['Pamplona'],
        Valencia: ['Alicante', 'Castellón de la Plana', 'Valencia'],
    },
    ET: {'Addis Ababa': ['Addis Ababa'], Oromia: ['Adama']},
    FI: {
        Lapland: ['Rovaniemi'],
        'North Ostrobothnia': ['Oulu'],
        'North Savo': ['Kuopio'],
        Pirkanmaa: ['Tampere'],
        'Southwest Finland': ['Turku'],
        Uusimaa: [['Helsinki', ['Kallio', 'Kamppi', 'Pasila', 'Punavuori']], 'Espoo', 'Vantaa'],
    },
    FJ: {Central: ['Suva'], Western: ['Nadi']},
    FR: {
        'Auvergne-Rhône-Alpes': ['Annecy', 'Clermont-Ferrand', 'Grenoble', 'Lyon', 'Saint-Étienne'],
        'Bourgogne-Franche-Comté': ['Besançon', 'Dijon'],
        Brittany: ['Brest', 'Quimper', 'Rennes'],
        'Centre-Val de Loire': ['Orléans', 'Tours'],
        Corsica: ['Ajaccio', 'Bastia'],
        'Grand Est': ['Metz', 'Mulhouse', 'Nancy', 'Reims', 'Strasbourg'],
        'Hauts-de-France': ['Amiens', 'Lille', 'Roubaix'],
        Normandy: ['Caen', 'Le Havre', 'Rouen'],
        'Nouvelle-Aquitaine': ['Biarritz', 'Bordeaux', 'Limoges', 'Poitiers'],
        Occitanie: ['Montpellier', 'Nîmes', 'Perpignan', 'Toulouse'],
        'Pays de la Loire': ['Angers', 'Le Mans', 'Nantes'],
        "Provence-Alpes-Côte d'Azur": ['Aix-en-Provence', 'Avignon', 'Cannes', 'Marseille', 'Nice', 'Toulon'],
        'Île-de-France': [
            ['Paris', ['1er Arrondissement', '2e Arrondissement', '4e Arrondissement', '7e Arrondissement', '8e Arrondissement', '9e Arrondissement', '11e Arrondissement', '15e Arrondissement', '16e Arrondissement']],
            'Boulogne-Billancourt', 'Nanterre', 'Saint-Denis', 'Versailles',
        ],
    },
    GA: {Estuaire: ['Libreville']},
    GB: {
        England: [
            ['Birmingham', ['City Centre', 'Digbeth', 'Edgbaston']],
            ['London', ['Camden', 'Canary Wharf', 'City of London', 'Greenwich', 'Hackney', 'Islington', 'Kensington and Chelsea', 'Lambeth', 'Southwark', 'Tower Hamlets', 'Westminster']],
            ['Manchester', ['City Centre', 'Didsbury', 'Salford', 'Trafford']],
            'Bath', 'Brighton', 'Bristol', 'Cambridge', 'Coventry', 'Leeds', 'Leicester', 'Liverpool', 'Newcastle upon Tyne', 'Nottingham', 'Oxford', 'Reading', 'Sheffield', 'Southampton', 'York',
        ],
        'Northern Ireland': ['Belfast', 'Derry'],
        Scotland: [['Edinburgh', ['Leith', 'New Town', 'Old Town']], ['Glasgow', ['City Centre', 'West End']], 'Aberdeen', 'Dundee', 'Inverness'],
        Wales: ['Cardiff', 'Newport', 'Swansea'],
    },
    GE: {Adjara: ['Batumi'], Imereti: ['Kutaisi'], Tbilisi: ['Tbilisi']},
    GH: {'Greater Accra': ['Accra'], Ashanti: ['Kumasi']},
    GR: {
        Attica: [['Athens', ['Kolonaki', 'Piraeus', 'Syntagma']]],
        'Central Macedonia': ['Thessaloniki'],
        Crete: ['Heraklion'],
        'Western Greece': ['Patras'],
    },
    GT: {Guatemala: ['Guatemala City']},
    HK: {
        'Hong Kong': [
            ['Hong Kong', ['Central and Western', 'Eastern', 'Islands', 'Kowloon City', 'Kwai Tsing', 'Kwun Tong', 'North', 'Sai Kung', 'Sha Tin', 'Sham Shui Po', 'Southern', 'Tai Po', 'Tsuen Wan', 'Tuen Mun', 'Wan Chai', 'Wong Tai Sin', 'Yau Tsim Mong', 'Yuen Long']],
        ],
    },
    HN: {'Cortés': ['San Pedro Sula'], 'Francisco Morazán': ['Tegucigalpa']},
    HR: {'City of Zagreb': ['Zagreb'], 'Primorje-Gorski Kotar': ['Rijeka'], 'Split-Dalmatia': ['Split']},
    HT: {Ouest: ['Port-au-Prince']},
    HU: {
        Budapest: [['Budapest', ['District V', 'District VI', 'District XI']]],
        'Borsod-Abaúj-Zemplén': ['Miskolc'],
        'Csongrád-Csanád': ['Szeged'],
        'Győr-Moson-Sopron': ['Győr'],
        'Hajdú-Bihar': ['Debrecen'],
    },
    ID: {
        Bali: ['Badung', 'Denpasar'],
        'Central Java': ['Semarang', 'Surakarta'],
        'East Java': ['Malang', 'Surabaya'],
        Jakarta: [['Jakarta', ['Central Jakarta', 'East Jakarta', 'North Jakarta', 'South Jakarta', 'West Jakarta']]],
        'North Sumatra': ['Medan'],
        'South Sulawesi': ['Makassar'],
        'West Java': ['Bandung', 'Bekasi', 'Bogor', 'Depok'],
        Yogyakarta: ['Yogyakarta'],
    },
    IE: {
        Connacht: ['Galway'],
        Leinster: [['Dublin', ['Dublin 1', 'Dublin 2', 'Dublin 4', 'Dublin 8']]],
        Munster: ['Cork', 'Limerick', 'Waterford'],
    },
    IL: {Central: ['Rishon LeZion'], Haifa: ['Haifa'], Jerusalem: ['Jerusalem'], Southern: ['Beersheba'], 'Tel Aviv': [['Tel Aviv', ['Central Tel Aviv', 'Jaffa', 'Ramat Aviv']], 'Herzliya']},
    IN: {
        'Andhra Pradesh': ['Vijayawada', 'Visakhapatnam'],
        Assam: ['Guwahati'],
        Bihar: ['Patna'],
        Chandigarh: ['Chandigarh'],
        Delhi: [['New Delhi', ['Connaught Place', 'Dwarka', 'Saket']]],
        Gujarat: ['Ahmedabad', 'Surat', 'Vadodara'],
        Haryana: ['Faridabad', 'Gurugram'],
        Karnataka: ['Bengaluru', 'Mangaluru', 'Mysuru'],
        Kerala: ['Kochi', 'Thiruvananthapuram'],
        'Madhya Pradesh': ['Bhopal', 'Indore'],
        Maharashtra: ['Mumbai', 'Nagpur', 'Nashik', 'Pune'],
        Odisha: ['Bhubaneswar'],
        Punjab: ['Amritsar', 'Ludhiana'],
        Rajasthan: ['Jaipur', 'Udaipur'],
        'Tamil Nadu': ['Chennai', 'Coimbatore', 'Madurai'],
        Telangana: ['Hyderabad'],
        'Uttar Pradesh': ['Agra', 'Kanpur', 'Lucknow', 'Noida', 'Varanasi'],
        'West Bengal': ['Kolkata'],
    },
    IQ: {Baghdad: ['Baghdad'], Basra: ['Basra'], Erbil: ['Erbil']},
    IR: {Fars: ['Shiraz'], Isfahan: ['Isfahan'], 'Khorasan Razavi': ['Mashhad'], Tehran: ['Tehran']},
    IS: {Capital: ['Reykjavík'], Northeastern: ['Akureyri']},
    IT: {
        Abruzzo: ["L'Aquila"],
        Apulia: ['Bari'],
        Calabria: ['Reggio Calabria'],
        Campania: ['Naples', 'Salerno'],
        'Emilia-Romagna': ['Bologna', 'Modena', 'Parma'],
        'Friuli-Venezia Giulia': ['Trieste'],
        Lazio: [['Rome', ['Centro Storico', 'EUR', 'Prati', 'Trastevere']]],
        Liguria: ['Genoa'],
        Lombardy: [['Milan', ['Centro Storico', 'Navigli', 'Porta Nuova']], 'Bergamo', 'Brescia'],
        Marche: ['Ancona'],
        Piedmont: ['Turin'],
        Sardinia: ['Cagliari'],
        Sicily: ['Catania', 'Palermo'],
        'Trentino-Alto Adige': ['Bolzano', 'Trento'],
        Tuscany: ['Florence', 'Pisa', 'Siena'],
        Umbria: ['Perugia'],
        Veneto: ['Padua', 'Venice', 'Verona'],
    },
    JM: {'Saint Andrew': ['Kingston'], 'Saint James': ['Montego Bay']},
    JO: {Amman: ['Amman'], Aqaba: ['Aqaba'], Irbid: ['Irbid']},
    JP: {
        Aichi: [['Nagoya', ['Chikusa', 'Higashi', 'Naka', 'Nakamura']], 'Okazaki', 'Toyota'],
        Akita: ['Akita'], Aomori: ['Aomori', 'Hachinohe'],
        Chiba: ['Chiba', 'Funabashi', 'Ichikawa', 'Kashiwa'],
        Ehime: ['Matsuyama'], Fukui: ['Fukui'],
        Fukuoka: [['Fukuoka', ['Chuo', 'Hakata', 'Higashi', 'Jonan']], 'Kitakyushu', 'Kurume'],
        Fukushima: ['Fukushima', 'Koriyama'], Gifu: ['Gifu'], Gunma: ['Maebashi', 'Takasaki'],
        Hiroshima: ['Fukuyama', 'Hiroshima'],
        Hokkaido: [['Sapporo', ['Chuo', 'Higashi', 'Kita', 'Toyohira']], 'Asahikawa', 'Hakodate'],
        Hyogo: [['Kobe', ['Chuo', 'Higashinada', 'Hyogo', 'Nada']], 'Himeji', 'Nishinomiya'],
        Ibaraki: ['Mito', 'Tsukuba'], Ishikawa: ['Kanazawa'], Iwate: ['Morioka'],
        Kagawa: ['Takamatsu'], Kagoshima: ['Kagoshima'],
        Kanagawa: [['Yokohama', ['Kohoku', 'Naka', 'Nishi', 'Tsurumi']], 'Kawasaki', 'Sagamihara'],
        Kochi: ['Kochi'], Kumamoto: ['Kumamoto'],
        Kyoto: [['Kyoto', ['Fushimi', 'Higashiyama', 'Kamigyo', 'Nakagyo', 'Shimogyo']], 'Uji'],
        Mie: ['Tsu', 'Yokkaichi'], Miyagi: ['Sendai'], Miyazaki: ['Miyazaki'],
        Nagano: ['Matsumoto', 'Nagano'], Nagasaki: ['Nagasaki'], Nara: ['Nara'], Niigata: ['Niigata'],
        Oita: ['Oita'], Okayama: ['Kurashiki', 'Okayama'], Okinawa: ['Naha'],
        Osaka: [['Osaka', ['Chuo', 'Kita', 'Naniwa', 'Nishi', 'Tennoji', 'Yodogawa']], 'Sakai', 'Toyonaka'],
        Saga: ['Saga'], Saitama: ['Kawagoe', 'Kawaguchi', 'Saitama'], Shiga: ['Otsu'], Shimane: ['Matsue'],
        Shizuoka: ['Hamamatsu', 'Shizuoka'], Tochigi: ['Utsunomiya'], Tokushima: ['Tokushima'],
        Tokyo: [['Tokyo', ['Bunkyo', 'Chiyoda', 'Chuo', 'Meguro', 'Minato', 'Ota', 'Setagaya', 'Shibuya', 'Shinagawa', 'Shinjuku', 'Taito', 'Toshima']]],
        Tottori: ['Tottori'], Toyama: ['Toyama'], Wakayama: ['Wakayama'], Yamagata: ['Yamagata'], Yamaguchi: ['Shimonoseki', 'Yamaguchi'], Yamanashi: ['Kofu'],
    },
    KE: {Kisumu: ['Kisumu'], Mombasa: ['Mombasa'], Nairobi: ['Nairobi'], Nakuru: ['Nakuru']},
    KG: {Bishkek: ['Bishkek'], Osh: ['Osh']},
    KH: {'Phnom Penh': ['Phnom Penh'], 'Siem Reap': ['Siem Reap']},
    KR: {
        Busan: [['Busan', ['Busanjin-gu', 'Dong-gu', 'Haeundae-gu', 'Jung-gu', 'Suyeong-gu']]],
        Chungbuk: ['Cheongju', 'Chungju'], Chungnam: ['Asan', 'Cheonan'],
        Daegu: ['Daegu'], Daejeon: ['Daejeon'],
        Gangwon: ['Chuncheon', 'Gangneung', 'Wonju'],
        Gwangju: ['Gwangju'], Gyeongbuk: ['Gumi', 'Gyeongju', 'Pohang'],
        Gyeonggi: ['Anyang', 'Bucheon', 'Goyang', 'Hwaseong', 'Pangyo', 'Seongnam', 'Suwon', 'Yongin'],
        Gyeongnam: ['Changwon', 'Gimhae', 'Jinju'],
        Incheon: [['Incheon', ['Bupyeong-gu', 'Jung-gu', 'Namdong-gu', 'Yeonsu-gu']]],
        Jeju: ['Jeju City', 'Seogwipo'], Jeonbuk: ['Jeonju'], Jeonnam: ['Mokpo', 'Suncheon', 'Yeosu'],
        Sejong: ['Sejong'],
        Seoul: [['Seoul', ['Gangnam-gu', 'Gwangjin-gu', 'Jongno-gu', 'Jung-gu', 'Mapo-gu', 'Seocho-gu', 'Seongdong-gu', 'Songpa-gu', 'Yeongdeungpo-gu', 'Yongsan-gu']]],
        Ulsan: ['Ulsan'],
    },
    KW: {AlAsimah: ['Kuwait City'], Hawalli: ['Hawalli']},
    KZ: {Almaty: ['Almaty'], Astana: ['Astana'], Shymkent: ['Shymkent']},
    LA: {'Luang Prabang': ['Luang Prabang'], Vientiane: ['Vientiane']},
    LB: {Beirut: ['Beirut'], 'Mount Lebanon': ['Jounieh']},
    LI: {Vaduz: ['Vaduz']},
    LK: {Central: ['Kandy'], Western: ['Colombo']},
    LT: {Kaunas: ['Kaunas'], Klaipėda: ['Klaipėda'], Vilnius: ['Vilnius']},
    LU: {Luxembourg: ['Esch-sur-Alzette', 'Luxembourg City']},
    LV: {Liepāja: ['Liepāja'], Riga: ['Riga']},
    LY: {Benghazi: ['Benghazi'], Tripoli: ['Tripoli']},
    MA: {'Casablanca-Settat': ['Casablanca'], 'Fès-Meknès': ['Fez'], 'Marrakech-Safi': ['Marrakesh'], 'Rabat-Salé-Kénitra': ['Rabat'], 'Tanger-Tetouan-Al Hoceima': ['Tangier']},
    MC: {Monaco: ['Monte Carlo']},
    MD: {Chișinău: ['Chișinău']},
    ME: {Podgorica: ['Podgorica']},
    MG: {Analamanga: ['Antananarivo']},
    MK: {Skopje: ['Skopje']},
    ML: {Bamako: ['Bamako']},
    MM: {Mandalay: ['Mandalay'], Yangon: ['Yangon']},
    MN: {Ulaanbaatar: ['Ulaanbaatar']},
    MO: {Macau: [['Macau', ['Coloane', 'Cotai', 'Nossa Senhora de Fátima', 'Santo António', 'Sé', 'São Lázaro', 'Taipa']]]},
    MT: {Malta: ['Valletta', 'Sliema']},
    MU: {'Port Louis': ['Port Louis']},
    MV: {'Malé': ['Malé']},
    MX: {
        'Baja California': ['Mexicali', 'Tijuana'],
        Chihuahua: ['Chihuahua', 'Ciudad Juárez'],
        Guanajuato: ['León'],
        Jalisco: ['Guadalajara', 'Zapopan'],
        'Mexico City': [['Mexico City', ['Benito Juárez', 'Coyoacán', 'Cuauhtémoc', 'Miguel Hidalgo']]],
        'Nuevo León': ['Monterrey', 'San Pedro Garza García'],
        Puebla: ['Puebla'],
        Querétaro: ['Querétaro'],
        'Quintana Roo': ['Cancún'],
        Yucatán: ['Mérida'],
    },
    MY: {
        Johor: ['Johor Bahru'], Kedah: ['Alor Setar'],
        'Kuala Lumpur': [['Kuala Lumpur', ['Bangsar', 'Bukit Bintang', 'KLCC', 'Mont Kiara']]],
        Melaka: ['Malacca'], Penang: ['George Town'], Perak: ['Ipoh'],
        Sabah: ['Kota Kinabalu'], Sarawak: ['Kuching'],
        Selangor: ['Cyberjaya', 'Petaling Jaya', 'Shah Alam', 'Subang Jaya'],
    },
    MZ: {Maputo: ['Maputo']},
    NA: {Khomas: ['Windhoek']},
    NG: {Abuja: ['Abuja'], Kano: ['Kano'], Lagos: ['Ikeja', 'Lagos'], Rivers: ['Port Harcourt']},
    NI: {Managua: ['Managua']},
    NL: {
        Drenthe: ['Assen'],
        Flevoland: ['Almere'],
        Friesland: ['Leeuwarden'],
        Gelderland: ['Arnhem', 'Nijmegen'],
        Groningen: ['Groningen'],
        Limburg: ['Maastricht'],
        'North Brabant': ['Breda', 'Eindhoven', 'Tilburg'],
        'North Holland': [['Amsterdam', ['Centrum', 'Noord', 'West', 'Zuid']], 'Haarlem'],
        Overijssel: ['Enschede', 'Zwolle'],
        'South Holland': ['Delft', 'Leiden', 'Rotterdam', 'The Hague'],
        Utrecht: ['Utrecht'],
        Zeeland: ['Middelburg'],
    },
    NO: {
        Agder: ['Kristiansand'],
        Oslo: [['Oslo', ['Frogner', 'Grünerløkka', 'Sentrum']]],
        Rogaland: ['Stavanger'],
        Troms: ['Tromsø'],
        Trøndelag: ['Trondheim'],
        Vestland: ['Bergen'],
    },
    NP: {Bagmati: ['Kathmandu', 'Lalitpur'], Gandaki: ['Pokhara']},
    NZ: {
        Auckland: [['Auckland', ['CBD', 'Newmarket', 'North Shore']]],
        Canterbury: ['Christchurch'],
        Otago: ['Dunedin', 'Queenstown'],
        Waikato: ['Hamilton'],
        Wellington: ['Wellington'],
    },
    OM: {Dhofar: ['Salalah'], Muscat: ['Muscat']},
    PA: {Panamá: ['Panama City']},
    PE: {Arequipa: ['Arequipa'], Cusco: ['Cusco'], 'La Libertad': ['Trujillo'], Lima: ['Lima']},
    PG: {'National Capital': ['Port Moresby']},
    PH: {
        Cebu: ['Cebu City'], Davao: ['Davao City'],
        'Metro Manila': [['Manila', ['Bonifacio Global City', 'Makati', 'Mandaluyong', 'Pasig', 'Quezon City']]],
    },
    PK: {Islamabad: ['Islamabad'], 'Khyber Pakhtunkhwa': ['Peshawar'], Punjab: ['Faisalabad', 'Lahore', 'Rawalpindi'], Sindh: ['Karachi']},
    PL: {
        'Greater Poland': ['Poznań'],
        'Lesser Poland': ['Kraków'],
        'Lower Silesia': ['Wrocław'],
        Masovia: [['Warsaw', ['Mokotów', 'Praga', 'Wola', 'Śródmieście']]],
        Pomerania: ['Gdańsk', 'Gdynia'],
        Silesia: ['Katowice'],
        Łódź: ['Łódź'],
    },
    PR: {'San Juan': ['San Juan']},
    PS: {'West Bank': ['Ramallah']},
    PT: {
        Aveiro: ['Aveiro'],
        Azores: ['Ponta Delgada'],
        Braga: ['Braga', 'Guimarães'],
        Coimbra: ['Coimbra'],
        Faro: ['Faro', 'Lagos'],
        Lisbon: [['Lisbon', ['Baixa', 'Belém', 'Chiado', 'Parque das Nações']], 'Cascais', 'Sintra'],
        Madeira: ['Funchal'],
        Porto: [['Porto', ['Boavista', 'Cedofeita', 'Ribeira']], 'Vila Nova de Gaia'],
        Setúbal: ['Setúbal'],
    },
    PY: {Asunción: ['Asunción']},
    QA: {AlWakrah: ['Al Wakrah'], Doha: ['Doha']},
    RO: {
        Brașov: ['Brașov'],
        Bucharest: [['Bucharest', ['Sector 1', 'Sector 2', 'Sector 3']]],
        Cluj: ['Cluj-Napoca'],
        Constanța: ['Constanța'],
        Iași: ['Iași'],
        Timiș: ['Timișoara'],
    },
    RS: {Belgrade: ['Belgrade'], Nišava: ['Niš'], 'South Bačka': ['Novi Sad']},
    RU: {
        Chelyabinsk: ['Chelyabinsk'],
        Irkutsk: ['Irkutsk'],
        Kaliningrad: ['Kaliningrad'],
        Krasnodar: ['Krasnodar', 'Sochi'],
        Krasnoyarsk: ['Krasnoyarsk'],
        Moscow: [['Moscow', ['Central', 'Eastern', 'Northern', 'Southern', 'Western', 'Zelenograd']]],
        'Moscow Oblast': ['Balashikha', 'Khimki', 'Podolsk'],
        'Nizhny Novgorod': ['Nizhny Novgorod'],
        Novosibirsk: ['Novosibirsk'],
        Omsk: ['Omsk'],
        Perm: ['Perm'],
        Primorsky: ['Vladivostok'],
        Rostov: ['Rostov-on-Don'],
        'Saint Petersburg': [['Saint Petersburg', ['Admiralteysky', 'Petrogradsky', 'Tsentralny', 'Vasileostrovsky']]],
        Samara: ['Samara'],
        Sverdlovsk: ['Yekaterinburg'],
        Tatarstan: ['Kazan'],
        Voronezh: ['Voronezh'],
    },
    RW: {Kigali: ['Kigali']},
    SA: {
        'Eastern Province': ['Dammam', 'Dhahran', 'Khobar'],
        Madinah: ['Medina'],
        Makkah: ['Jeddah', 'Mecca'],
        Riyadh: [['Riyadh', ['Al Malaz', 'Diplomatic Quarter', 'Olaya']]],
    },
    SE: {
        Skåne: ['Helsingborg', 'Lund', 'Malmö'],
        Stockholm: [['Stockholm', ['Kista', 'Norrmalm', 'Södermalm', 'Östermalm']]],
        Uppsala: ['Uppsala'],
        Västerbotten: ['Umeå'],
        'Västra Götaland': ['Gothenburg'],
    },
    SG: {Singapore: [['Singapore', ['Central Region', 'Changi', 'Jurong East', 'Marina Bay', 'Orchard', 'Tampines', 'Woodlands']]]},
    SI: {Ljubljana: ['Ljubljana'], Maribor: ['Maribor']},
    SK: {Bratislava: ['Bratislava'], Košice: ['Košice']},
    SN: {Dakar: ['Dakar']},
    SV: {'San Salvador': ['San Salvador']},
    SY: {Aleppo: ['Aleppo'], Damascus: ['Damascus']},
    TH: {
        Bangkok: [['Bangkok', ['Bang Rak', 'Chatuchak', 'Khlong Toei', 'Pathum Wan', 'Watthana']]],
        'Chiang Mai': ['Chiang Mai'],
        Chonburi: ['Pattaya'],
        Phuket: ['Phuket'],
    },
    TJ: {Dushanbe: ['Dushanbe']},
    TM: {Ashgabat: ['Ashgabat']},
    TN: {Sfax: ['Sfax'], Tunis: ['Tunis']},
    TR: {
        Ankara: ['Ankara'], Antalya: ['Antalya'], Bursa: ['Bursa'],
        Istanbul: [['Istanbul', ['Beşiktaş', 'Beyoğlu', 'Fatih', 'Kadıköy', 'Şişli']]],
        Izmir: ['Izmir'],
    },
    TT: {'Port of Spain': ['Port of Spain']},
    TW: {
        Chiayi: ['Chiayi'],
        Hsinchu: [['Hsinchu', ['East', 'North', 'Xiangshan']], 'Zhubei'],
        Kaohsiung: [['Kaohsiung', ['Fengshan', 'Gushan', 'Lingya', 'Qianzhen', 'Sanmin', 'Zuoying']]],
        Keelung: ['Keelung'],
        'New Taipei': [['New Taipei', ['Banqiao', 'Sanchong', 'Tamsui', 'Xindian', 'Xinzhuang', 'Xizhi', 'Yonghe', 'Zhonghe']]],
        Taichung: [['Taichung', ['Beitun', 'Central', 'Nantun', 'North', 'West', 'Xitun']]],
        Tainan: [['Tainan', ['Annan', 'Anping', 'East', 'North', 'South', 'Yongkang']]],
        Taipei: [['Taipei', ['Beitou', 'Da-an', 'Datong', 'Nangang', 'Neihu', 'Shilin', 'Songshan', 'Wanhua', 'Wenshan', 'Xinyi', 'Zhongshan', 'Zhongzheng']]],
        Taoyuan: [['Taoyuan', ['Bade', 'Dayuan', 'Guishan', 'Pingzhen', 'Taoyuan', 'Zhongli']]],
    },
    TZ: {'Dar es Salaam': ['Dar es Salaam'], Dodoma: ['Dodoma']},
    UA: {
        Dnipropetrovsk: ['Dnipro'],
        Kharkiv: ['Kharkiv'],
        Kyiv: [['Kyiv', ['Pecherskyi', 'Podilskyi', 'Shevchenkivskyi']]],
        Lviv: ['Lviv'],
        Odesa: ['Odesa'],
        Zaporizhzhia: ['Zaporizhzhia'],
    },
    UG: {Central: ['Kampala']},
    US: {
        Alabama: ['Birmingham', 'Huntsville', 'Mobile', 'Montgomery'],
        Alaska: ['Anchorage', 'Fairbanks', 'Juneau'],
        Arizona: ['Chandler', 'Mesa', 'Phoenix', 'Scottsdale', 'Tempe', 'Tucson'],
        Arkansas: ['Fayetteville', 'Little Rock'],
        California: [
            ['Los Angeles', ['Beverly Hills', 'Downtown', 'Hollywood', 'Santa Monica', 'Venice', 'Westwood']],
            ['San Diego', ['Downtown', 'Gaslamp Quarter', 'La Jolla']],
            ['San Francisco', ['Financial District', 'Mission District', 'Richmond', 'SoMa', 'Sunset']],
            ['San Jose', ['Downtown', 'North San Jose', 'Willow Glen']],
            'Cupertino', 'Fremont', 'Irvine', 'Mountain View', 'Oakland', 'Palo Alto', 'Pasadena', 'Sacramento', 'Santa Clara', 'Sunnyvale',
        ],
        Colorado: ['Aurora', 'Boulder', 'Colorado Springs', 'Denver'],
        Connecticut: ['Bridgeport', 'Hartford', 'New Haven', 'Stamford'],
        Delaware: ['Dover', 'Newark', 'Wilmington'],
        'District of Columbia': [['Washington', ['Capitol Hill', 'Downtown', 'Dupont Circle', 'Georgetown']]],
        Florida: [
            ['Miami', ['Brickell', 'Downtown', 'Miami Beach', 'Wynwood']],
            'Fort Lauderdale', 'Jacksonville', 'Orlando', 'St. Petersburg', 'Tampa',
        ],
        Georgia: [['Atlanta', ['Buckhead', 'Downtown', 'Midtown']], 'Augusta', 'Savannah'],
        Hawaii: ['Hilo', 'Honolulu'],
        Idaho: ['Boise', 'Meridian'],
        Illinois: [['Chicago', ['Hyde Park', 'Lincoln Park', 'River North', 'The Loop', 'West Loop']], 'Aurora', 'Naperville', 'Springfield'],
        Indiana: ['Bloomington', 'Fort Wayne', 'Indianapolis'],
        Iowa: ['Cedar Rapids', 'Des Moines'],
        Kansas: ['Kansas City', 'Overland Park', 'Wichita'],
        Kentucky: ['Lexington', 'Louisville'],
        Louisiana: ['Baton Rouge', 'New Orleans'],
        Maine: ['Augusta', 'Portland'],
        Maryland: ['Annapolis', 'Baltimore', 'Bethesda', 'Silver Spring'],
        Massachusetts: [['Boston', ['Back Bay', 'Beacon Hill', 'Downtown', 'Seaport']], 'Cambridge', 'Somerville', 'Worcester'],
        Michigan: ['Ann Arbor', 'Detroit', 'Grand Rapids', 'Lansing'],
        Minnesota: ['Minneapolis', 'Rochester', 'Saint Paul'],
        Mississippi: ['Gulfport', 'Jackson'],
        Missouri: ['Kansas City', 'Springfield', 'St. Louis'],
        Montana: ['Billings', 'Missoula'],
        Nebraska: ['Lincoln', 'Omaha'],
        Nevada: ['Henderson', 'Las Vegas', 'Reno'],
        'New Hampshire': ['Manchester', 'Nashua'],
        'New Jersey': ['Hoboken', 'Jersey City', 'Newark', 'Princeton'],
        'New Mexico': ['Albuquerque', 'Santa Fe'],
        'New York': [
            ['New York', ['Bronx', 'Brooklyn', 'Financial District', 'Manhattan', 'Midtown', 'Queens', 'Staten Island']],
            'Albany', 'Buffalo', 'Rochester', 'Syracuse',
        ],
        'North Carolina': ['Charlotte', 'Durham', 'Greensboro', 'Raleigh'],
        'North Dakota': ['Bismarck', 'Fargo'],
        Ohio: ['Cincinnati', 'Cleveland', 'Columbus', 'Dayton'],
        Oklahoma: ['Oklahoma City', 'Tulsa'],
        Oregon: ['Eugene', 'Hillsboro', 'Portland', 'Salem'],
        Pennsylvania: ['Allentown', 'Harrisburg', 'Philadelphia', 'Pittsburgh'],
        'Rhode Island': ['Providence', 'Warwick'],
        'South Carolina': ['Charleston', 'Columbia', 'Greenville'],
        'South Dakota': ['Rapid City', 'Sioux Falls'],
        Tennessee: ['Chattanooga', 'Knoxville', 'Memphis', 'Nashville'],
        Texas: [
            ['Austin', ['Downtown', 'North Austin', 'South Congress']],
            ['Dallas', ['Downtown', 'Oak Lawn', 'Uptown']],
            ['Houston', ['Downtown', 'Galleria', 'Midtown']],
            'El Paso', 'Fort Worth', 'Plano', 'San Antonio',
        ],
        Utah: ['Ogden', 'Provo', 'Salt Lake City'],
        Vermont: ['Burlington', 'Montpelier'],
        Virginia: ['Alexandria', 'Arlington', 'Ashburn', 'Reston', 'Richmond', 'Virginia Beach'],
        Washington: [
            ['Seattle', ['Ballard', 'Belltown', 'Capitol Hill', 'Downtown', 'South Lake Union']],
            'Bellevue', 'Redmond', 'Spokane', 'Tacoma',
        ],
        'West Virginia': ['Charleston', 'Morgantown'],
        Wisconsin: ['Green Bay', 'Madison', 'Milwaukee'],
        Wyoming: ['Casper', 'Cheyenne'],
    },
    UY: {Montevideo: ['Montevideo']},
    UZ: {Samarkand: ['Samarkand'], Tashkent: ['Tashkent']},
    VE: {Capital: ['Caracas'], Carabobo: ['Valencia'], Zulia: ['Maracaibo']},
    VN: {
        'Da Nang': ['Da Nang'],
        Hanoi: [['Hanoi', ['Ba Dinh', 'Cau Giay', 'Dong Da', 'Hoan Kiem']]],
        'Ho Chi Minh': [['Ho Chi Minh City', ['Binh Thanh', 'District 1', 'District 3', 'District 7', 'Thu Duc']]],
        'Khánh Hòa': ['Nha Trang'],
    },
    XK: {Pristina: ['Pristina']},
    YE: {Aden: ['Aden'], Sanaa: ['Sanaa']},
    ZA: {
        'Eastern Cape': ['Gqeberha'],
        Gauteng: ['Johannesburg', 'Pretoria', 'Sandton'],
        'KwaZulu-Natal': ['Durban'],
        'Western Cape': ['Cape Town'],
    },
    ZM: {Copperbelt: ['Ndola'], Lusaka: ['Lusaka']},
    ZW: {Bulawayo: ['Bulawayo'], Harare: ['Harare']},
};

interface IndexedCountryData {
    regions: string[];
    citiesByRegion: Map<string, string[]>;
    allCities: string[];
    districtsByCity: Map<string, string[]>;
    allDistricts: string[];
}

interface GeoIndexes {
    byCountry: Map<string, IndexedCountryData>;
    regionLookup: Map<string, { country: string; region: string }>;
    cityLookup: Map<string, { country: string; region: string; city: string }>;
    districtLookup: Map<string, { country: string; region: string; city: string; district: string }>;
}

let cachedIndexes: GeoIndexes | null = null;

function compareCode(a: string, b: string): number {
    return a < b ? -1 : a > b ? 1 : 0;
}

function getIndexes(): GeoIndexes {
    if (cachedIndexes) return cachedIndexes;
    const byCountry = new Map<string, IndexedCountryData>();
    const regionLookup = new Map<string, { country: string; region: string }>();
    const cityLookup = new Map<string, { country: string; region: string; city: string }>();
    const districtLookup = new Map<string, { country: string; region: string; city: string; district: string }>();

    for (const [country, regionsObj] of Object.entries(GEO_HIERARCHY)) {
        const regions: string[] = [];
        const citiesByRegion = new Map<string, string[]>();
        const allCities: string[] = [];
        const districtsByCity = new Map<string, string[]>();
        const allDistricts: string[] = [];

        for (const [regionName, citySpecs] of Object.entries(regionsObj)) {
            regions.push(regionName);
            const rKey = regionName.toLowerCase();
            if (!regionLookup.has(rKey)) {
                regionLookup.set(rKey, {country, region: regionName});
            }

            const regionCities: string[] = [];
            for (const spec of citySpecs) {
                const cityName = typeof spec === 'string' ? spec : spec[0];
                const districts = typeof spec === 'string' ? [] : spec[1];
                regionCities.push(cityName);
                if (!allCities.includes(cityName)) allCities.push(cityName);
                const cKey = cityName.toLowerCase();
                if (!cityLookup.has(cKey)) cityLookup.set(cKey, {country, region: regionName, city: cityName});

                if (districts.length > 0) {
                    const existing = districtsByCity.get(cKey) || [];
                    for (const d of districts) {
                        if (!existing.includes(d)) existing.push(d);
                        if (!allDistricts.includes(d)) allDistricts.push(d);
                        const dKey = d.toLowerCase();
                        if (!districtLookup.has(dKey)) {
                            districtLookup.set(dKey, {country, region: regionName, city: cityName, district: d});
                        }
                    }
                    existing.sort(compareCode);
                    districtsByCity.set(cKey, existing);
                }
            }
            regionCities.sort(compareCode);
            citiesByRegion.set(rKey, regionCities);
        }

        regions.sort(compareCode);
        allCities.sort(compareCode);
        allDistricts.sort(compareCode);

        byCountry.set(country, {
            regions,
            citiesByRegion,
            allCities,
            districtsByCity,
            allDistricts,
        });
    }

    cachedIndexes = {byCountry, regionLookup, cityLookup, districtLookup};
    return cachedIndexes;
}

/**
 * Derive the deterministic i18n lookup key for one canonical place name.
 */
export function geoTranslationKey(name: string): string {
    return 'geo.' + name
        .replace(/[^\x00-\x7F]/g, ch => {
            const base = ch.normalize('NFD').replace(/[\u0300-\u036f]/g, '');
            const cp = ch.codePointAt(0);
            return cp !== undefined ? `${base}${cp.toString(36)}` : base;
        })
        .toLowerCase()
        .replace(/[^a-z0-9]+/g, '_')
        .replace(/^_|_$/g, '');
}

function formatPlaceOption(name: string, translate?: GeoTranslateFn): GeoSelectOption {
    if (!translate) return {value: name, label: name, keywords: name};
    const key = geoTranslationKey(name);
    const translated = translate(key);
    if (translated && translated !== key && translated !== name) {
        return {
            value: name,
            label: `${translated} (${name})`,
            keywords: `${name} ${translated}`,
        };
    }
    return {value: name, label: name, keywords: name};
}

let cachedDisplayNamesLocale = '';
let cachedDisplayNames: Intl.DisplayNames | null = null;

function getRegionDisplayNames(locale: string): Intl.DisplayNames | null {
    const target = locale || 'en-US';
    if (cachedDisplayNamesLocale === target) return cachedDisplayNames;
    cachedDisplayNamesLocale = target;
    try {
        cachedDisplayNames = typeof Intl !== 'undefined' && typeof Intl.DisplayNames === 'function'
            ? new Intl.DisplayNames([target], {type: 'region'})
            : null;
    } catch {
        cachedDisplayNames = null;
    }
    return cachedDisplayNames;
}

/**
 * List all ISO 3166-1 alpha-2 countries sorted strictly by English ISO code,
 * applying i18n country overrides (e.g. China prefix for HK / MO / TW) while keeping ISO values canonical.
 */
export function getCountryOptions(locale = 'en-US', translate?: GeoTranslateFn): GeoSelectOption[] {
    const displayNames = getRegionDisplayNames(locale);
    let englishNames: Intl.DisplayNames | null = null;
    if (!locale.toLowerCase().startsWith('en')) {
        try {
            englishNames = typeof Intl !== 'undefined' && typeof Intl.DisplayNames === 'function'
                ? new Intl.DisplayNames(['en'], {type: 'region'})
                : null;
        } catch {
            englishNames = null;
        }
    }

    const orderedCodes = [...ALL_COUNTRY_CODES].sort(compareCode);

    return orderedCodes.map(code => {
        let intlLocalized = code;
        try {
            intlLocalized = displayNames?.of(code) || code;
        } catch {
            intlLocalized = code;
        }
        const overrideKey = `geo.country.${code}`;
        const override = translate ? translate(overrideKey) : overrideKey;
        const localized = override && override !== overrideKey ? override : intlLocalized;
        let english = '';
        if (englishNames) {
            try {
                english = englishNames.of(code) || '';
            } catch {
                english = '';
            }
        }
        const label = localized && localized !== code ? `${localized} (${code})` : code;
        const keywords = [code, localized, intlLocalized !== localized ? intlLocalized : '', english].filter(Boolean).join(' ');
        return {value: code, label, keywords};
    });
}

/**
 * List regions / provinces / states for a selected country code, sorted by canonical English name.
 */
export function getRegionOptions(countryCode: string, translate?: GeoTranslateFn): GeoSelectOption[] {
    const code = String(countryCode || '').trim().toUpperCase();
    if (!code) return [];
    const data = getIndexes().byCountry.get(code);
    if (!data) return [];
    return data.regions.map(name => formatPlaceOption(name, translate));
}

/**
 * List cities for a selected country and optional parent region, sorted by canonical English name.
 */
export function getCityOptions(countryCode: string, region = '', translate?: GeoTranslateFn): GeoSelectOption[] {
    const code = String(countryCode || '').trim().toUpperCase();
    if (!code) return [];
    const data = getIndexes().byCountry.get(code);
    if (!data) return [];
    const regKey = String(region || '').trim().toLowerCase();
    const list = regKey ? (data.citiesByRegion.get(regKey) || []) : data.allCities;
    return list.map(name => formatPlaceOption(name, translate));
}

/**
 * List districts / counties for a selected country, optional region, and optional city, sorted by canonical English name.
 */
export function getDistrictOptions(
    countryCode: string,
    region = '',
    city = '',
    translate?: GeoTranslateFn,
): GeoSelectOption[] {
    const code = String(countryCode || '').trim().toUpperCase();
    if (!code) return [];
    const data = getIndexes().byCountry.get(code);
    if (!data) return [];

    const cityKey = String(city || '').trim().toLowerCase();
    if (cityKey) {
        const list = data.districtsByCity.get(cityKey) || [];
        return list.map(name => formatPlaceOption(name, translate));
    }

    const regKey = String(region || '').trim().toLowerCase();
    if (regKey) {
        const cities = data.citiesByRegion.get(regKey) || [];
        const collected: string[] = [];
        for (const c of cities) {
            const ds = data.districtsByCity.get(c.toLowerCase()) || [];
            for (const d of ds) {
                if (!collected.includes(d)) collected.push(d);
            }
        }
        collected.sort(compareCode);
        return collected.map(name => formatPlaceOption(name, translate));
    }

    return data.allDistricts.map(name => formatPlaceOption(name, translate));
}

/**
 * Infer parent country / region / city for an existing rule value when loading into Visual mode.
 */
export function resolveLocationParents(
    kind: 'region' | 'city' | 'district',
    value: string,
): GeoParentMatch {
    const key = String(value || '').trim().toLowerCase();
    if (!key) return {};
    const indexes = getIndexes();
    if (kind === 'region') {
        const hit = indexes.regionLookup.get(key);
        return hit ? {country: hit.country} : {};
    }
    if (kind === 'city') {
        const hit = indexes.cityLookup.get(key);
        return hit ? {country: hit.country, region: hit.region} : {};
    }
    const hit = indexes.districtLookup.get(key);
    return hit ? {country: hit.country, region: hit.region, city: hit.city} : {};
}
