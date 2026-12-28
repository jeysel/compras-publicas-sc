-- ─────────────────────────────────────────────────────────────────────────────
-- stg_conferencia_registro.sql
-- Registros conferidos um a um (spec 051). O primeiro bloco foi lido na ficha do
-- Portal da Transparência. O segundo compara o original e o atual entre si, com o
-- objeto e com os empenhos publicados: são contratos que as regras de valor
-- tinham posto em conferência e que voltam para a soma.
-- É modelo, e não seed, porque `dbt seed` nunca roda em base real. Um tipo só por
-- registro:
--   empenhado        aberto que passou o contrato adiante: conta o empenhado
--   em_dobro         mesmo contrato registrado duas vezes: sai da soma, e conta o
--                    registro em nu_contrato_relacionado
--   original         encerrado que continua pelo valor original, porque o final
--                    está mais longe do que foi pago
--   original_sem_final  conta o original; o atual publicado é que não serve, e não
--                    há diferença a mostrar
--   final            o original publicado não serve: conta o atual
--   alteracao_unica  uma alteração responde por quase todo o aumento, com o pago
--                    muito abaixo do atual: não vira destaque da página inicial
--   assinatura       a ficha mostra alterações posteriores já somadas no original
--                    publicado: conta o valor na assinatura (exceção da spec 021).
--                    Duas contas fecham no centavo: assinatura + todas as alterações
--                    = atual, e assinatura + alterações até uma data = original
--   assinatura_sem_final  o mesmo, quando o atual publicado também não serve: uma
--                    alteração está muito acima do que foi pago. Não há diferença a
--                    mostrar
--   original_alterado  o original publicado também já inclui alterações, mas não dá
--                    para trocar: parte delas pode ser parcela já prevista, a conta
--                    não fecha em uma data ou o registro já conta pelo final. A
--                    ficha só avisa
-- Valores e situação são os que a fonte publicava na conferência. Se um deles
-- mudar, a linha deixa de valer (int_conferencia_registro) e o registro aparece no
-- relatório da carga como "reconferir".
-- ─────────────────────────────────────────────────────────────────────────────

select
    cod_unidade_gestora::varchar as cod_unidade_gestora,
    cod_gestao::varchar as cod_gestao,
    nu_contrato::varchar as nu_contrato,
    tipo::text as tipo,
    vl_original::numeric(18, 2) as vl_original_conferido,
    vl_atual::numeric(18, 2) as vl_atual_conferido,
    ds_situacao::text as ds_situacao_conferida,
    vl_conta::numeric(18, 2) as vl_conta,
    nu_contrato_relacionado::varchar as nu_contrato_relacionado,
    texto::text as texto,
    'Ficha do contrato no Portal da Transparência de SC'::text as fonte,
    '2026-12-28'::date as dt_conferencia
from (
    values
    (
        '540096', '54096', '2024CT000287', 'empenhado', 70043354.70, 70043354.70, 'Em Alteração',
        3279003.54, '2024CT000953',
        'Foram empenhados R$ 3.279.003,54, e o contrato continuou em 2024CT000953'
    ),
    (
        '450001', '1', '2025CT001020', 'empenhado', 133799045.94, 133799045.94, 'Vencido',
        65985332.64, '2026CT001318',
        'Foram empenhados R$ 65.985.332,64, e o contrato continuou em 2026CT001318'
    ),
    (
        '540096', '54096', '2023CT005623', 'empenhado', 55527294.44, 55527294.44, 'A Empenhar',
        2929674.03, '2024CT000964',
        'Foram empenhados R$ 2.929.674,03, e o contrato continuou em 2024CT000964'
    ),
    (
        '540096', '54096', '2025CT001349', 'empenhado', 20520002.88, 20756859.57, 'Em Execução Especial',
        1881000.17, '2025CT004484',
        'Foram empenhados R$ 1.881.000,17, e o contrato continuou em 2025CT004484'
    ),
    (
        '480091', '48091', '2025CT004574', 'empenhado', 22192238.81, 22192238.81, 'Em Alteração',
        7756003.37, '2026CT003949',
        'Foram empenhados R$ 7.756.003,37, e o contrato continuou em 2026CT003949'
    ),
    (
        '160084', '16084', '2023CT000789', 'empenhado', 36810326.89, 36810326.89, 'Vencido',
        23450337.71, '2025CT008754',
        'Foram empenhados R$ 23.450.337,71, e o contrato continuou em 2025CT008754, 2025CT008354 e 2026CT008246'
    ),
    (
        '160091', '16091', '2018CT015266', 'empenhado', 9836511.02, 9836511.02, 'Vencido',
        4581932.15, '2020CT001680',
        'Foram empenhados R$ 4.581.932,15, e o contrato continuou em 2020CT001680, 2020CT001802 e 2020CT001803'
    ),
    (
        '160084', '16084', '2024CT000908', 'empenhado', 12032153.44, 12032153.44, 'Em Alteração',
        7098626.03, '2026CT002949',
        'Foram empenhados R$ 7.098.626,03, e o contrato continuou em 2026CT002949'
    ),
    (
        '450001', '1', '2026CT006444', 'em_dobro', 22636818.50, 22636818.50, 'Em Execução Especial',
        null, '2026CT006433',
        'Documento e valor iguais aos do 2026CT006433. Pago aqui: R$ 3.739,20; no outro: R$ 3.090.785,38'
    ),
    (
        '450001', '1', '2020CT001298', 'em_dobro', 9019565.04, 9019565.04, 'Em Execução Especial',
        null, '2020CT001441',
        'Documento, valor e objeto iguais aos do 2020CT001441. Nada foi pago aqui; no outro, R$ 8.744.596,47'
    ),
    (
        '450001', '1', '2026CT000381', 'em_dobro', 8540448.03, 8540448.03, 'A Empenhar',
        null, '2026CT000904',
        'Documento, valor e objeto iguais aos do 2026CT000904. Nada foi pago aqui; no outro, R$ 8.540.448,03'
    ),
    (
        '480091', '48091', '2026CT005737', 'em_dobro', 6161160.00, 6161160.00, 'A Empenhar',
        null, '2026CT005882',
        'Documento, valor e objeto iguais aos do 2026CT005882. Nada foi pago aqui; no outro, R$ 725.581,00'
    ),
    (
        '450001', '1', '2026CT002007', 'em_dobro', 4074517.30, 4074517.30, 'Em Execução Especial',
        null, '2026CT005232',
        'Documento, valor e objeto iguais aos do 2026CT005232. Nada foi pago aqui; no outro, R$ 443.659,15'
    ),
    (
        '450001', '1', '2026CT005225', 'em_dobro', 4074517.30, 4074517.30, 'Em Alteração',
        null, '2026CT005232',
        'Documento, valor e objeto iguais aos do 2026CT005232. Nada foi pago aqui; no outro, R$ 443.659,15'
    ),
    (
        '160097', '16097', '2026CT001365', 'em_dobro', 3238999.80, 3238999.80, 'A Empenhar',
        null, '2025CT003876',
        'Documento, valor e objeto iguais aos do 2025CT003876. Nada foi pago aqui; no outro, R$ 323.775,47'
    ),
    (
        '450001', '1', '2026CT003191', 'em_dobro', 3102463.33, 3102463.33, 'A Empenhar',
        null, '2026CT003523',
        'Documento, valor e objeto iguais aos do 2026CT003523. Nada foi pago aqui; no outro, R$ 3.102.463,30'
    ),
    (
        '450001', '1', '2026CT001948', 'em_dobro', 1813922.60, 1813922.60, 'Em Execução Especial',
        null, '2026CT005220',
        'Documento, valor e objeto iguais aos do 2026CT005220. Nada foi pago aqui; no outro, R$ 311.609,09'
    ),
    (
        '160090', '16090', '2026CT002937', 'em_dobro', 1700000.00, 1700000.00, 'A Empenhar',
        null, '2026CT003920',
        'Documento, valor e objeto iguais aos do 2026CT003920. Nada foi pago aqui; no outro, R$ 1.700.000,00'
    ),
    (
        '540096', '54096', '2026CT004323', 'em_dobro', 1654408.80, 1654408.80, 'Em Alteração',
        null, '2026CT005526',
        'Documento, valor e objeto iguais aos do 2026CT005526. Pago aqui: R$ 45.414,40; no outro: R$ 567.680,00'
    ),
    (
        '410009', '1', '2021CT000552', 'em_dobro', 2100600.00, 2100600.00, 'Em Execução Especial',
        null, '2021CT000971',
        'Documento, valor e objeto iguais aos do 2021CT000971. Nada foi pago aqui; no outro, R$ 1.898.860,48'
    ),
    (
        '450001', '1', '2026CT007558', 'em_dobro', 618547.13, 618547.13, 'A Empenhar',
        null, '2025CT006032',
        'Documento, valor e objeto iguais aos do 2025CT006032. Nada foi pago aqui; no outro, R$ 614.532,31'
    ),
    (
        '450001', '1', '2026CT007559', 'em_dobro', 693366.49, 693366.49, 'A Empenhar',
        null, '2025CT006033',
        'Documento, valor e objeto iguais aos do 2025CT006033. Nada foi pago aqui; no outro, R$ 636.180,47'
    ),
    (
        '450001', '1', '2026CT008001', 'em_dobro', 229698.90, 229698.90, 'A Empenhar',
        null, '2025CT006034',
        'Documento, valor e objeto iguais aos do 2025CT006034. Nada foi pago aqui; no outro, R$ 192.058,07'
    ),
    (
        '450001', '1', '2026CT007519', 'em_dobro', 161764.41, 161764.41, 'A Empenhar',
        null, '2025CT006038',
        'Documento, valor e objeto iguais aos do 2025CT006038. Nada foi pago aqui; no outro, R$ 136.075,92'
    ),
    (
        '450001', '1', '2026CT006651', 'em_dobro', 398867.91, 398867.91, 'Em Execução Especial',
        null, '2025CT006043',
        'Documento, valor e objeto iguais aos do 2025CT006043. Pago aqui: R$ 65.372,81; no outro: R$ 201.509,36'
    ),
    (
        '450001', '1', '2026CT007898', 'em_dobro', 210199.91, 210199.91, 'A Empenhar',
        null, '2025CT006047',
        'Documento, valor e objeto iguais aos do 2025CT006047. Nada foi pago aqui; no outro, R$ 208.383,45'
    ),
    (
        '450001', '1', '2026CT007350', 'em_dobro', 374510.00, 374510.00, 'A Empenhar',
        null, '2025CT006069',
        'Documento, valor e objeto iguais aos do 2025CT006069. Nada foi pago aqui; no outro, R$ 374.509,99'
    ),
    (
        '450001', '1', '2026CT007352', 'em_dobro', 460197.50, 460197.50, 'A Empenhar',
        null, '2025CT006072',
        'Documento, valor e objeto iguais aos do 2025CT006072. Nada foi pago aqui; no outro, R$ 224.945,08'
    ),
    (
        '450001', '1', '2026CT007351', 'em_dobro', 378200.00, 378200.00, 'A Empenhar',
        null, '2025CT006076',
        'Documento, valor e objeto iguais aos do 2025CT006076. Nada foi pago aqui; no outro, R$ 208.935,05'
    ),
    (
        '450001', '1', '2026CT006652', 'em_dobro', 412299.98, 412299.98, 'A Empenhar',
        null, '2025CT006077',
        'Documento, valor e objeto iguais aos do 2025CT006077. Nada foi pago aqui; no outro, R$ 278.938,25'
    ),
    (
        '450001', '1', '2026CT007096', 'em_dobro', 305152.38, 305152.38, 'A Empenhar',
        null, '2025CT006081',
        'Documento, valor e objeto iguais aos do 2025CT006081. Nada foi pago aqui; no outro, R$ 222.107,05'
    ),
    (
        '450001', '1', '2026CT007517', 'em_dobro', 149940.27, 149940.27, 'A Empenhar',
        null, '2025CT006082',
        'Documento, valor e objeto iguais aos do 2025CT006082. Nada foi pago aqui; no outro, R$ 98.839,11'
    ),
    (
        '450001', '1', '2026CT006659', 'em_dobro', 495608.47, 495608.47, 'A Empenhar',
        null, '2025CT006087',
        'Documento, valor e objeto iguais aos do 2025CT006087. Nada foi pago aqui; no outro, R$ 270.584,75'
    ),
    (
        '450001', '1', '2026CT006658', 'em_dobro', 183736.56, 183736.56, 'A Empenhar',
        null, '2025CT006090',
        'Documento, valor e objeto iguais aos do 2025CT006090. Nada foi pago aqui; no outro, R$ 183.735,91'
    ),
    (
        '450001', '1', '2026CT006657', 'em_dobro', 276043.07, 276043.07, 'A Empenhar',
        null, '2025CT006089',
        'Documento, valor e objeto iguais aos do 2025CT006089. Nada foi pago aqui; no outro, R$ 274.879,98'
    ),
    (
        '450001', '1', '2026CT007580', 'em_dobro', 506520.57, 506520.57, 'A Empenhar',
        null, '2025CT006092',
        'Documento, valor e objeto iguais aos do 2025CT006092. Nada foi pago aqui; no outro, R$ 328.778,97'
    ),
    (
        '450001', '1', '2026CT006656', 'em_dobro', 358001.75, 358001.75, 'A Empenhar',
        null, '2025CT006093',
        'Documento, valor e objeto iguais aos do 2025CT006093. Nada foi pago aqui; no outro, R$ 261.401,57'
    ),
    (
        '450001', '1', '2026CT007652', 'em_dobro', 559999.00, 559999.00, 'A Empenhar',
        null, '2025CT006094',
        'Documento, valor e objeto iguais aos do 2025CT006094. Nada foi pago aqui; no outro, R$ 103.799,50'
    ),
    (
        '450001', '1', '2026CT007581', 'em_dobro', 408553.43, 408553.43, 'A Empenhar',
        null, '2025CT006095',
        'Documento, valor e objeto iguais aos do 2025CT006095. Nada foi pago aqui; no outro, R$ 145.684,80'
    ),
    (
        '450001', '1', '2026CT007520', 'em_dobro', 346028.81, 346028.81, 'Em Execução Especial',
        null, '2025CT006096',
        'Documento, valor e objeto iguais aos do 2025CT006096. Pago aqui: R$ 8.242,13; no outro: R$ 276.083,15'
    ),
    (
        '450001', '1', '2026CT007513', 'em_dobro', 353387.17, 353387.17, 'Em Execução Especial',
        null, '2025CT006097',
        'Documento, valor e objeto iguais aos do 2025CT006097. Pago aqui: R$ 9.899,67; no outro: R$ 300.493,60'
    ),
    (
        '450001', '1', '2026CT007881', 'em_dobro', 597999.97, 597999.97, 'A Empenhar',
        null, '2025CT005993',
        'Documento, valor e objeto iguais aos do 2025CT005993. Nada foi pago aqui; no outro, R$ 597.999,97'
    ),
    (
        '450001', '1', '2024CT001030', 'original', 13961885.40, 1984880.00, 'Encerrado',
        null, null,
        'Nas somas, este contrato entra pelo valor original'
    ),
    (
        '530025', '1', '2018CT011200', 'original', 3200000.00, 2976565.60, 'Encerrado',
        null, null,
        'Nas somas, este contrato entra pelo valor original'
    ),
    (
        '540096', '54096', '2025CT004461', 'alteracao_unica', 14630537.30, 231865278.23, 'Em Execução Especial',
        null, null,
        'Uma alteração de 2026 acrescentou R$ 214,3 mi. Pago até 28/12/2026: R$ 16,6 mi'
    ),
    (
        '470022', '1', '2021CT002334', 'alteracao_unica', 1650594.60, 64122465.84, 'Vencido',
        null, null,
        'Uma alteração de 2024 acrescentou R$ 58,1 mi. Pago até 28/12/2026: R$ 6,5 mi'
    ),
    (
        '480091', '48091', '2018CT015481', 'assinatura', 390250209.42, 112498300.42, 'Encerrado',
        259071074.98, null,
        'O valor original publicado já inclui R$ 131.179.134,44 em alterações de 22/12/2022 a 17/10/2024'
    ),
    (
        '480091', '48091', '2019CT006066', 'assinatura', 161679850.56, 47867843.39, 'Encerrado',
        105354000.06, null,
        'O valor original publicado já inclui R$ 56.325.850,50 em alterações de 19/12/2022 a 20/02/2025'
    ),
    (
        '480091', '48091', '2025CT008542', 'assinatura', 149976930.03, 149976930.03, 'Em Execução Especial',
        136439799.84, null,
        'O valor original publicado já inclui R$ 13.537.130,19 em alterações de 25/06/2026 a 26/08/2026'
    ),
    (
        '480091', '48091', '2018CT015466', 'assinatura', 149401770.35, 53293532.15, 'Encerrado',
        96024221.61, null,
        'O valor original publicado já inclui R$ 53.377.548,74 em alterações de 22/12/2022 a 09/10/2024'
    ),
    (
        '540096', '54096', '2022CT005403', 'assinatura_sem_final', 6476368432.60, 6474559478.26, 'Encerrado',
        683672.92, null,
        'O valor original publicado já inclui alterações de 27/10/2022 a 20/02/2025. Uma delas, de R$ 6,47 bi, não combina '
        || 'com o pago, de R$ 6,6 mi. Nas somas, entra o valor na assinatura'
    ),
    (
        '160020', '1', '2022CT000803', 'assinatura_sem_final', 276014837.25, 274752894.02, 'Encerrado',
        2717946.00, null,
        'O valor original publicado já inclui alterações de 26/05/2022 a 26/10/2023. Uma delas, de R$ 268,5 mi, não combina '
        || 'com o pago, de R$ 6,7 mi. Nas somas, entra o valor na assinatura'
    ),
    (
        '160091', '16091', '2017CT011676', 'original', 1791.60, 257990.40, 'Encerrado',
        null, null,
        'O valor atual inclui prorrogações ou aumentos posteriores. Nas somas, entra o valor original'
    ),
    (
        '540096', '54096', '2020CT004825', 'original', 13412571.61, 90534.82, 'Encerrado',
        null, null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '450001', '1', '2024CT000790', 'original_alterado', 119249892.79, 45589293.51, 'Encerrado',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    ),
    (
        '480091', '48091', '2020CT005380', 'assinatura', 98451017.83, 98765240.48, 'Vencido',
        32090119.42, null,
        'O valor original publicado já inclui R$ 66.360.898,41 em alterações de 14/11/2022 a 28/04/2026'
    ),
    (
        '480091', '48091', '2020CT005391', 'assinatura', 79311107.69, 32716564.90, 'Encerrado',
        33840951.14, null,
        'O valor original publicado já inclui R$ 45.470.156,55 em alterações de 30/11/2022 a 01/01/2025'
    ),
    (
        '540096', '54096', '2024CT000953', 'assinatura', 77445702.71, 80069432.63, 'Em Execução Especial',
        67167085.48, null,
        'O valor original publicado já inclui R$ 10.278.617,23 em alterações de 18/10/2024 a 22/09/2025'
    ),
    (
        '520002', '1', '2022CT006345', 'original_alterado', 76104389.13, 77085526.98, 'Em Execução Especial',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    ),
    (
        '450001', '1', '2026CT001318', 'assinatura', 71882341.15, 78243848.83, 'Em Execução Especial',
        68899977.92, null,
        'O valor original publicado já inclui uma alteração de 15/09/2026, de R$ 2.982.363,23'
    ),
    (
        '480091', '48091', '2021CT005682', 'assinatura', 66946073.62, 66881235.58, 'Em Execução Especial',
        19217751.60, null,
        'O valor original publicado já inclui R$ 47.728.322,02 em alterações de 27/07/2023 a 29/06/2026'
    ),
    (
        '520001', '1', '2022CT006325', 'assinatura', 60164465.72, 85633332.58, 'Em Execução Especial',
        20776813.68, null,
        'O valor original publicado já inclui R$ 39.387.652,04 em alterações de 24/01/2023 a 13/08/2025'
    ),
    (
        '450001', '1', '2024CT000757', 'original_alterado', 58037718.38, 54557275.65, 'Encerrado',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    ),
    (
        '480091', '48091', '2022CT006758', 'assinatura', 57867062.13, 74486619.04, 'Em Execução Especial',
        12100056.00, null,
        'O valor original publicado já inclui R$ 45.767.006,13 em alterações de 16/05/2023 a 19/08/2025'
    ),
    (
        '480091', '48091', '2020CT005379', 'assinatura', 52723714.74, 18964352.66, 'Encerrado',
        18311250.00, null,
        'O valor original publicado já inclui R$ 34.412.464,74 em alterações de 14/11/2022 a 21/08/2025'
    ),
    (
        '450001', '1', '2023CT000536', 'assinatura', 51592684.94, 53505669.40, 'Encerrado',
        34719959.90, null,
        'O valor original publicado já inclui R$ 16.872.725,04 em alterações de 14/02/2023 a 06/10/2023'
    ),
    (
        '470092', '47092', '2016CT007368', 'original_alterado', 457631004.20, 457631004.20, 'Vencido',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    ),
    (
        '160020', '1', '2022CT000693', 'original_alterado', 208197507.64, 275486850.40, 'A Empenhar',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    ),
    (
        '450001', '1', '2023CT005393', 'original_alterado', 115123923.29, 61924299.61, 'Encerrado',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    ),
    (
        '450001', '1', '2025CT000928', 'original_alterado', 101542845.43, 116545292.99, 'Em Execução Especial',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    ),
    (
        '450001', '1', '2023CT005313', 'original_alterado', 97597698.22, 53383672.22, 'Encerrado',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    ),
    (
        '540096', '54096', '2021CT000526', 'original_alterado', 78418090.17, 78418090.17, 'Em Execução Especial',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    ),
    (
        '480091', '48091', '2019CT006082', 'original_alterado', 76873601.76, 25727038.91, 'Encerrado',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    ),
    (
        '440023', '1', '2017CT010091', 'original_alterado', 76427716.35, 73043198.59, 'Encerrado',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    ),
    (
        '450001', '1', '2023CT000533', 'original_alterado', 70063663.91, 48426109.97, 'Encerrado',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    ),
    (
        '520001', '1', '2021CT004627', 'original_alterado', 65536111.50, 87218308.72, 'Vencido',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    ),
    (
        '520001', '1', '2024CT000746', 'original_alterado', 61441827.92, 61441827.92, 'Em Execução Especial',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    ),
    (
        '450001', '1', '2024CT000745', 'original_alterado', 55266827.29, 53548309.86, 'Encerrado',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    ),
    (
        '540096', '54096', '2024CT000964', 'original_alterado', 54415198.15, 62019946.08, 'Em Execução Especial',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    ),
    (
        '520001', '1', '2020CT002666', 'original_alterado', 51486760.86, 37342409.53, 'Encerrado',
        null, null,
        'O valor original publicado já inclui alterações posteriores à assinatura'
    )
) as conferidos (
    cod_unidade_gestora, cod_gestao, nu_contrato, tipo, vl_original, vl_atual, ds_situacao, vl_conta,
    nu_contrato_relacionado, texto
)

union all

select
    cod_unidade_gestora,
    cod_gestao,
    nu_contrato,
    tipo,
    vl_original::numeric(18, 2),
    vl_atual::numeric(18, 2),
    ds_situacao,
    vl_conta::numeric(18, 2),
    null,
    texto,
    'Valores e empenhos publicados no Portal da Transparência de SC',
    '2026-12-28'::date
from (
    values
    (
        '160085', '16085', '2020CT004370', 'final', 155939870.64, 2080737.04, 'Vencido',
        2080737.04,
        'O valor original publicado inclui um ajuste que foi desfeito. Nas somas, entra o valor final'
    ),
    (
        '530001', '1', 'CT-00269/2022', 'final', 23602153155.36, 5390370.02, 'Concluído',
        5390370.02,
        'O valor original publicado não combina com os outros dados do contrato. Nas somas, entra o valor final'
    ),
    (
        '530001', '1', '2020CT004866', 'final', 6270672958.20, 354622.42, 'Encerrado',
        354622.42,
        'O valor original publicado não combina com os outros dados do contrato. Nas somas, entra o valor final'
    ),
    (
        '530023', '1', '2016CT006428', 'final', 1172160000.00, 566102.86, 'Encerrado',
        566102.86,
        'O valor original publicado não combina com os outros dados do contrato. Nas somas, entra o valor final'
    ),
    (
        '450001', '1', '2021CT002172', 'final', 352252209.59, 276818.16, 'Encerrado',
        276818.16,
        'O valor original publicado não combina com os outros dados do contrato. Nas somas, entra o valor final'
    ),
    (
        '450001', '1', 'CT-00079/2022/SED', 'final', 336546460.00, 3939286.64, 'Concluído',
        3939286.64,
        'O valor original publicado não combina com os outros dados do contrato. Nas somas, entra o valor final'
    ),
    (
        '470030', '1', '2022CT002962', 'final', 23055550.00, 39523.80, 'A Empenhar',
        39523.80,
        'O valor original publicado não combina com os outros dados do contrato. Nas somas, entra o valor final'
    ),
    (
        '540096', '54096', '2021CT003368', 'original_sem_final', 82168356.64, 537653972.71, 'Em Execução Especial',
        null,
        'O valor atual publicado não combina com os outros dados do contrato. Nas somas, entra o valor original'
    ),
    (
        '330021', '1', '2025CT001727', 'original_sem_final', 11598625.72, 436582870696.72, 'Em Execução Especial',
        null,
        'O valor atual publicado não combina com os outros dados do contrato. Nas somas, entra o valor original'
    ),
    (
        '160020', '1', '2022CT000743', 'original_sem_final', 2557104.29, 1013987143.05, 'Encerrado',
        null,
        'O valor atual publicado não combina com os outros dados do contrato. Nas somas, entra o valor original'
    ),
    (
        '530001', '1', 'CT-00036/2023', 'original_sem_final', 224599.10, 55807094.01, 'Concluído',
        null,
        'O valor atual publicado não combina com os outros dados do contrato. Nas somas, entra o valor original'
    ),
    (
        '410012', '1', '2021CT003318', 'original_sem_final', 77774.74, 327045892.68, 'Vencido',
        null,
        'O valor atual publicado não combina com os outros dados do contrato. Nas somas, entra o valor original'
    ),
    (
        '350091', '35091', '2024CT011338', 'original_sem_final', 35376.00, 162184336.07, 'Em Execução Especial',
        null,
        'O valor atual publicado não combina com os outros dados do contrato. Nas somas, entra o valor original'
    ),
    (
        '540096', '54096', '2021CT002317', 'original_sem_final', 3200.00, 25819819.32, 'Em Execução Especial',
        null,
        'O valor atual publicado não combina com os outros dados do contrato. Nas somas, entra o valor original'
    ),
    (
        '160097', '16097', '2024CT000870', 'original_sem_final', 375000.00, -51101.41, 'Encerrado',
        null,
        'O valor atual publicado é negativo. Nas somas, entra o valor original'
    ),
    (
        '480091', '48091', '2024CT006799', 'original_sem_final', 107477.76, -46994.51, 'Encerrado',
        null,
        'O valor atual publicado é negativo. Nas somas, entra o valor original'
    ),
    (
        '530001', '1', 'CT-00090/2021', 'original', 11339000.00, 10906.43, 'Rescindido',
        null,
        'A obra foi rescindida. Nas somas, entra o valor original, como nas demais obras'
    ),
    (
        '410060', '1', 'RP-00001/2018/ADR-MFA', 'original', 1162866.91, 4138.61, 'Concluído',
        null,
        'A obra terminou abaixo do valor original. Nas somas, entra o valor original, como nas demais obras'
    ),
    (
        '450001', '1', '2022CT000501', 'original', 4914000.00, 72.18, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '450001', '1', '2022CT000499', 'original', 2840000.00, 2096.58, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '450001', '1', '2022CT000500', 'original', 2019600.00, 2063.08, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160097', '16097', '2021CT001803', 'original', 1500000.00, 14832.44, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160091', '16091', '2022CT003499', 'original', 1295521.52, 6792.48, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '480091', '48091', '2025CT000544', 'original', 1064899.20, 7233.26, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '450001', '1', '2019CT002272', 'original', 1000000.00, 8067.09, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '450001', '1', '2021CT003121', 'original', 972000.00, 6000.00, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '480091', '48091', '2023CT000327', 'original', 921898.80, 2859.43, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160097', '16097', '2018CT007497', 'original', 839728.56, 4736.50, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '480091', '48091', '2022CT003542', 'original', 734762.22, 2703.12, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160097', '16097', '2024CT007787', 'original', 672721.36, 3587.49, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160097', '16097', '2017CT011575', 'original', 627341.83, 3055.00, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160097', '16097', '2021CT003344', 'original', 519200.00, 3377.31, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '450001', '1', '2019CT003151', 'original', 500000.00, 2959.76, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '270029', '1', '2018CT008639', 'original', 149500.00, 805.30, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160097', '16097', '2017CT012555', 'original', 145362.62, 326.70, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '410091', '41091', '2020CT000895', 'original', 115142.70, 1133.00, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '410052', '1', '2017CT007378', 'original', 105000.00, 701.21, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '410060', '1', '2018CT010376', 'original', 101961.85, 945.87, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '470001', '1', '2024CT000765', 'original', 90284.47, 181.90, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160097', '16097', '2023CT000737', 'original', 81840.00, 82.50, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '410051', '1', '2018CT010423', 'original', 72959.41, 207.97, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160091', '16091', '2017CT013033', 'original', 68280.00, 480.00, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160097', '16097', '2020CT005214', 'original', 67824.00, 314.00, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160097', '16097', '2017CT009020', 'original', 67090.00, 598.44, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '270024', '1', '2020CT002058', 'original', 44311.00, 182.10, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '440023', '1', '2016CT004709', 'original', 44040.00, 152.19, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '410036', '1', '2018CT007517', 'original', 40000.00, 131.90, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '410060', '1', '2017CT006264', 'original', 39204.50, 291.16, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160097', '16097', '2021CT001809', 'original', 30000.00, 176.29, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160097', '16097', '2021CT001815', 'original', 30000.00, 251.70, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '410048', '1', '2018CT007360', 'original', 30000.00, 228.41, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '470092', '47092', '2017CT006379', 'original', 29064.00, 115.12, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '410036', '1', '2018CT007549', 'original', 28500.00, 250.60, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '410038', '1', '2019CT001128', 'original', 27671.00, 177.33, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160097', '16097', '2017CT010889', 'original', 26738.00, 183.95, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '540096', '54096', '2016CT003459', 'original', 26231.00, 179.02, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '260001', '1', '2016CT003078', 'original', 22405.50, 161.21, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '260001', '1', '2016CT003099', 'original', 21063.00, 60.18, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '410048', '1', '2018CT010553', 'original', 20000.00, 140.00, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160097', '16097', '2018CT012314', 'original', 18981.30, 150.37, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '450001', '1', '2019CT002815', 'original', 18000.00, 139.52, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '410003', '1', '2016CT003747', 'original', 12442.00, 98.00, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160097', '16097', '2016CT004872', 'original', 12240.00, 89.05, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '260001', '1', '2016CT003244', 'original', 12193.00, 120.00, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '450001', '1', '2016CT003763', 'original', 11493.00, 67.72, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '470091', '47091', '2017CT006313', 'original', 10759.50, 70.11, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '470092', '47092', '2017CT006583', 'original', 10718.00, 86.28, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '440023', '1', '2020CT002921', 'original', 9391.42, 68.25, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '440001', '1', '2017CT009310', 'original', 8128.00, 22.50, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '470022', '1', '2020CT002373', 'original', 7200.00, 57.04, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '160097', '16097', '2017CT008031', 'original', 4717.02, 19.80, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '520001', '1', '2016CT006778', 'original', 4388.40, 22.80, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '260001', '1', '2017CT007835', 'original', 3439.20, 6.88, 'Encerrado',
        null,
        'O contrato terminou abaixo do valor original, e nenhum outro registro recebeu o saldo. Nas somas, entra o valor original'
    ),
    (
        '540096', '54096', '2016CT008623', 'original', 164000.00, 28923242.09, 'Em Execução Especial',
        null,
        'O valor atual inclui prorrogações ou aumentos posteriores. Nas somas, entra o valor original'
    ),
    (
        '540096', '54096', '2018CT015194', 'original', 31390.12, 4559390.12, 'Em Execução Especial',
        null,
        'O valor atual inclui prorrogações ou aumentos posteriores. Nas somas, entra o valor original'
    ),
    (
        '540096', '54096', '2020CT004006', 'original', 10000.00, 4040619.57, 'Em Execução Especial',
        null,
        'O valor atual inclui prorrogações ou aumentos posteriores. Nas somas, entra o valor original'
    ),
    (
        '160091', '16091', '2025CT003722', 'original', 2063.64, 214024.45, 'Em Execução Especial',
        null,
        'O valor atual inclui prorrogações ou aumentos posteriores. Nas somas, entra o valor original'
    ),
    (
        '410001', '1', '2025CT003605', 'original', 873.48, 149991.27, 'Em Execução Especial',
        null,
        'O valor atual inclui prorrogações ou aumentos posteriores. Nas somas, entra o valor original'
    )
) as liberados (
    cod_unidade_gestora, cod_gestao, nu_contrato, tipo, vl_original, vl_atual, ds_situacao, vl_conta, texto
)
