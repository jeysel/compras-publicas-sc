-- ─────────────────────────────────────────────────────────────────────────────
-- stg_conferencia_registro.sql
-- Registros do SIGEF lidos um a um na ficha do Portal da Transparência (spec 051).
-- É modelo, e não seed, porque `dbt seed` nunca roda em base real. Um tipo só por
-- registro:
--   empenhado        aberto que passou o contrato adiante: conta o empenhado
--   em_dobro         mesmo contrato registrado duas vezes: sai da soma, e conta o
--                    registro em nu_contrato_relacionado
--   original         encerrado que continua pelo valor original, porque o final
--                    está mais longe do que foi pago
--   alteracao_unica  uma alteração responde por quase todo o aumento, com o pago
--                    muito abaixo do atual: não vira destaque da página inicial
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
        'Foram pagos R$ 23.116.324,94: o valor original está mais perto do pago do que o final'
    ),
    (
        '530025', '1', '2018CT011200', 'original', 3200000.00, 2976565.60, 'Encerrado',
        null, null,
        'Foram pagos R$ 3.113.716,08: o valor original está mais perto do pago do que o final'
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
    )
) as conferidos (
    cod_unidade_gestora, cod_gestao, nu_contrato, tipo, vl_original, vl_atual, ds_situacao, vl_conta,
    nu_contrato_relacionado, texto
)
