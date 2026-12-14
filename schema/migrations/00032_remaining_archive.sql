-- +goose Up
-- +goose StatementBegin
CREATE TABLE web.archive_page (path text PRIMARY KEY, source_path text NOT NULL UNIQUE, source_sha256 text NOT NULL, title text NOT NULL, body text NOT NULL, locale text NOT NULL CHECK(locale IN ('ru','en','fr')));
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/da0923584c75b651','eng/history.html','fb9270a99b6405b82d61deccdd09bbb9d981369e282641040039bddfbf3276a2','History of the Temple','<h5>History of the Temple</h5>

<p>On the 18<sup>th</sup> of February 2000 priest Alexandr Zachkarov and the director of centre "Gelios" Valentina Urbanovich decided to open a home temple on the base of the Centre "Gelios" taking into account the Federal law "About freedom of conscience and religious communities", which says directly about the right to conduct religious services  in hospitals, children''s homes, homes for disabled, prisons and etc. For requests of the people who inhabit these institutions in premises especcialy singled? out for these aims by administrations. This idea was blessed by St.-Petersburg and Ladoga Metroplitan - Vladimir and supported by the chairman of the Education committee of St.-Petersburg - Vladimir Krilichevskyi.
</p><p>One of the "Gelios" Centre''s premises was restored by the collaborators, people and pupils of the children''s home and was given as a Temple, named in a Honour of the icon God''s Mother "Derzhavnaya".

</p><p>On the 15<sup>th</sup> of March 2000 the first patron Saint''s Day was held.

</p><p>On the 27<sup>th</sup> of May 2001 the icon of St.Cesarevich Alexey was gifted ti the Temple by the icon-paintor Igor Kalugin.

</p><p>In September 2002 - September 2003 services in the Temple were stopped temporary. In September 2003 the services were renewed.

</p><p>On the 18<sup>th</sup> of the September Dimitryi Kuligin became the Senior Priest of the Temple.

</p><p>On the 30<sup>th</sup> of the November 2003 the iconostasis wasa build.

</p><p>Since December 2003 regular pilgrimages trips were renewed.

</p><p>On the 21<sup>st</sup> of MArch 2004 the coordinative council was held to interrelate the temple of the God''s Mother icon "Derzhavnaya" and the administration of the centre "Gelios". Senior Priest of the temple Dimitryi Kuligin takes part in the pedagogical meetings, works out measures to help pupils with psycological problems. It is very important for our pupils bacause "Gelios" is a proofing  educational institution.
</p><p>On the 18<sup>th</sup> of the May 2004 on the birthday of St.Nickolay II the pupils of the children''s home "Gelios"  and the parishioners and their children with respectable icon of the Tzar son Alexey took part in a traditional city''s religious procession (with cross and banners) from Savior on the blood Cathedral to Kazanskyi Cathedral on Nevskyi Avenue.




</p>','en');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/03c2369997520805','eng/library/index.html','d2249bf8789d8f550409e7dbc79bf127e7f893041d31b60893778a732445254f','Orthodox library','<u><b>LIBRARY</b></u>
<br/><br/>


<h2>Translation of the Relics of Saint Edward, King and Martyr.</h2>
<i>3/16 September</i>
<br/><br/>
<div>
	<img alt="Saint Edward, King and Martyr" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/4ef066ccbd76d9c995be139b37611f7c05b38cf550f0d38a0a4fca02e0bad144.jpg"/><br/>
	<br/><br/>
</div>
<p><b>Troparion, tone 4:</b>
</p><p>Celebrating the newly manifest commemoration of the holy King Edward, who shone forth of old in the virtues and suffered undeservedly, we all bow down before the Ikon of his honoured countenance and in gladness cry out: Truly Thou art wonderful in Thy Saints, O God!
<br/><br/>

</p><h2>Saint Patrick, Enlightener of Ireland.</h2>
<i>17/30 March</i>
<br/><br/>
<p><b>Dismissal Hymn (Tone 2):</b>
</p><p>While thou didst live on earth, O blessed father Patrick, thou didst bind to thyself the strong name of the Holy Trinity, and faith in the undivided Trinity Who created the universe. Now that thou standest before the throne of the Holy Trinity, entreat Christ our God to save our souls!
<br/><br/>
</p><p><b>Another Dismissal Hymn (Tone 3):</b>
</p><p>O holy hierarch Patrick, wonderworker equal to the apostles, enlightener of the Irish land: entreat the merciful God, that He grant our souls remission of transgressions!
<br/><br/>

</p><p><b>Kontakion (Tone 7):</b>
May Christ be in the heart of everyone who thinks of thee,/ Christ in the mouth of those who speak to thee,/ Christ in every eye that sees thee,/ Christ in every ear that hears thy words,/ O blessed Patrick, our father.
<br/><br/>

<br/><br/><br/><br/><br/><br/>
</p><h2>The orthodox library (Russian) - <a href="/lib">Here</a>.</h2>
<br/><br/><br/><br/><br/><br/>','en');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/f12406498bc0a79f','eng/links.html','959010330db454ca0ffc9712b8b41b8cff2b6cc1bf19db4a4ab23433a8abb686','Links','<h5>LINKS</h5>
<ul>

	<li><a href="/"><img alt="The Church in a Honour of icon God''s Mother Derzhavnaya" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c4bfc12fb157554d72d80d23ae591719aa391672edc0da6eeb7f3c0f9d4ff3f1.gif"/></a> — <a href="/">The Church in a Honour of icon God''s Mother "Derzhavnaya"</a> (in Russian).</li>

	<li><a href="http://www.mitropolia-spb.ru/eng/planeng.shtml">The Metropolitanate of Saint-Peterburg</a>(in English).</li>
	<li><a href="http://www.mospat.ru/e_startpage">Russian Orthodox Church</a> (in Russian).</li>
	<li><a href="http://www.interfax-religion.com/">Interfax-Religion</a> (in English).</li>
	<li><a href="http://www.sourozh.org/">Diocese of Sourozh - Patriarchate of Moscow</a> (in English).</li>
	<li><a href="http://celtic-arc.upelsinka.com/index-eng.htm">Informational Portal and a specialized Library "The Celtic Arc"</a> (in English).</li>




    <p>Banner:<br/><br/>
    <img alt="" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c4bfc12fb157554d72d80d23ae591719aa391672edc0da6eeb7f3c0f9d4ff3f1.gif"/><br/><br/>
    Code:<br/>
	<pre>&lt;a href="http://www.derzhavnaya.spb.ru/eng/index.html" target="_blank"&gt;&lt;img src="http://www.derzhavnaya.spb.ru/img/derzhavnaya_banner_88x31.gif" width=88 heigh=31 border=0 alt="The Church in a Honour of icon God''s Mother Derzhavnaya" title="The Church in a Honour of icon God''s Mother Derzhavnaya"&gt;&lt;/a&gt;
    </pre>


</p></ul>','en');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/95618401f3de1d22','eng/road.html','bbf12fb62af89559bdb00108d2879cd8f07553cd979ca66350e67a19b96b1f90','Road to the temple','<h5>The "Gelios" Centre is the road to the temple</h5>

<div>Valentina Urbanovich,<br/>the director of the "Gelios" centre<br/><br/></div>

<img alt="" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/a867a6673d1bfe7163d517098480c610c2bde8c606b87f3b8afa3e4d530221c7.jpg"/>
<p>Vasya Muravyev (the surname and the name are changed) appeared in our children''s home at the age of fourteen. We tried to give him everything, as we could. For example, we knew his interest in box, and the teachers took him to the sport''s club. We tought him a drawing. He attended musical lessons with great pleasure. He studied well and joined the Army. But some time ago we learned that he died from drugs'' overdose.
</p><p>This incident plunged us into despair and showed that all the efforts of tutor, teachers, pedagogues, their attempts to substitute a family  for the child can''t guarantee the 100% positive result.
</p><p>High qualified specialists worked in our centre: teachers, scientists? psychologists. We organised a nursery-school (Gymnasium for the Little One''s), a school for individual development of a person "Levsha", a family-leisure club we had a department of consulting service for the inhabitants
, day shift school for unemployed people, circles and clubs for interest.
</p><p><img alt="" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/da4742e3b4c5bc6aa1f612b274ba687efdf55c0925f871c1721ceba7fb169857.jpg"/>
"Gelios" appropriated the status of Federal Experimental Platform in 1999.
</p><p>What could be done in our work? Or in other words, what could be done to hope  a child grow with moral pivot in his soul? It is a difficult job to educate person perfectly, it is a long and slow process which took a lot of time and efforts and on the other hand we see a bad manners, which are easy-learned.
</p><p>A Social departments for childish and adult inhabitants worked in our municipal district, we discovered teenagers, who was addicted to smelling glue on early stages, we searched for teenage crime groups and thus, worked with juvenile deliquency. Doctors, psychologists and lawers orginized free-consultation. But it wasn''t so effective as we thought, the results are so insignificant that they are not worth speaking about. If a person doesn''t have a pivot in his soul, he will be halpless with temptation and dirt of social community.
</p><p>The practise showed? that moral, spiritual pivot could be given only in the church.
</p><p>There were not a few childrens, who visited the church among our students. They attanded the church in their places of life on Sundays and holidays. And only such children had grown up could persist negative influence of social community. Our centre "Gelios" is only nine years old? that is why we don''t have a long statistics of course. But five years ago we decided to open a Russian Orthodox  Church Department. The federal law "About freedom of conscience and religious communities" says about the right to conduct religious service in children homes.
</p><p>It was opened four years ago with the blessing of St.-Petersburg and Ladoga Metropolitan - Vladimir and agreement with the Head а the Education Committee of St.-Petersburg. There were permanent  religious servises for our pupils and their relatives, collaborators of the centre and for every desired people in the temple. Our children had the opportunity to attend home temple in any time they wanted without any force.
</p><p>However, nowdays finances are limited in all acpects of the centre, besides the children''s home.Pupils attend different schools and kindergartens.
</p><p>In spite of changes, we tried to support spiritual education of our pupils.
</p><p>It is very important for me, that all my collaborators support this affair. They understand a person can live without good knoledge of physics or chimistry. But he can''t live without inner harmony, with discord in his soul. He doesn''t reach success, if he won''t know religious rules: not to lie, not to steal, not to live without love and etc.
</p><div><img alt="" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/32a0ec1bce708ea38f10bf999ce2f2ccf122a0c414edfa8322ee33a5f3eb772a.jpg"/></div>
<p>Our children will never have such love and care as children in normal good families. Teachers and collaborators from the children''s home can''t give them parents love. However, there is love and abundance, which must save our boys and girls - it is love to God and God''s love. And our orthodox temple will help our children to learn the aim of the life, to feel themselves more confident they firmly by God''s hand from shocks of the fate.




</p>','en');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/5108bf22d02b1332','fr/contact.html','b5d8298638dbd4b158fd52ba9f70eff076280a896508078dda426912993215c6','Notre adresse','<h5>Notre adresse.</h5>
<br/>
<b>Notre adresse</b>: Saint-Petersbourg, avenue Marshal Zhoukov, maison numero 60-1-b (Санкт-Петербург, пр. М.Жукова, д.60, корпус 1, литера Б).<br/>
<br/>
Pour voir le plan d''acces cliquez sur le lien: <a href="https://media.derzhavnaya.spb.ru/library/eb1c7cb08a118b363a1b9e1907064928070f902b5c40817f548d7031e9814317.jpg"> plan 1</a> ou <a href="https://media.derzhavnaya.spb.ru/library/dfa1423212ddfa14408112ba8d8fd7b2c9ee1c7b3f00d5ee4fb0d03407b7393a.jpg">plan 2</a>.
<br/>
Plus en detail - <a href="/contacts">ici</a>.
<br/>
<br/>
<b>téléphone</b>: +7 (812) 710-29-80<br/>
<b>télécopie</b>: +7 (812) 710-29-80<br/>
<b>courriel</b>: mail®derzhavnaya¸spb·ru

<br/>
<br/>
<p> Pour ceux qui désirent nous aider par le versement de dons occasionnels ou réguliers, vous trouverez ci-dessous nos références bancaires. Merci d''avance.
</p><h5>Nos accessoires</h5>
<br/>
<b>ИНН</b>: 7802154576
<br/><b>КПП</b>: 784201001
<br/><b>БИК</b>: 044030766
<br/><b>Расчетный счет</b>: № 40703810101000505592
<br/><b>к/с</b>: № 30101810400000000766
<br/><b>ОГРН</b>: 1037858011960
<br/>Филиал "Петровский" ОАО Банк "Открытие" г.Санкт-Петербург
<br/><br/>
<b>WebMoney:</b>
<br/>WMID: 116963789425
<br/>R506936892275
<br/>Z565874080535
<br/>E162288026904
<br/>U172787073033
<br/>B302292877084
<br/><br/>
<br/>','fr');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/19383433b4a4ccea','fr/links.html','ccb9e1703b002bfc811367c9d180d1b0b132a8fb4385f5e91cc2f9a3e1e73636','Liens vers d’autres sites','<h5>LIENS vers d''autres sites.</h5>
<ul>





	<li><a href="http://www.metropolit-anthony.orc.ru/eng/"><span>Metropolitan Anthony of  Sourozh Library</span></a>  —
<a href="http://www.metropolit-anthony.orc.ru/eng/">Metropolite Antoine de Souroge</a> (en anglais).</li>
	<li><a href="http://www.mospat.ru/"><span>Официальный Web-сервер Русской Православной Церкви</span></a> — <a href="http://www.mospat.ru/">Eglise orthodoxe russe</a>(en russe).</li>
	<li><a href="http://www.mospat.ru/e_startpage">Йglise orthodoxe russe</a> (en anglais).</li>
	<li><a href="http://la-france-orthodoxe.net/ru"><span>La France orthodoxe vue de la Russie</span></a>  —
<a href="http://la-france-orthodoxe.net/ru">La France orthodoxe. Vue de la Russie</a> (en russe).</li>
	<li><a href="http://la-france-orthodoxe.net/fr"><span>La France orthodoxe vue de la Russie</span></a>  — <a href="http://la-france-orthodoxe.net/fr">La France orthodoxe. Vue de la Russie</a> (en franзais).</li>
	<li><a href="http://www.orthodoxie.com/">Orthodoxie</a>.  — Objectif du site est la diffusion d’informations en langue francaise sur l’orthodoxie en France et dans le monde (en franзais).</li>
	<li><a href="http://www.strasbourg-reor.org/index.php?newlang=french"><span></span></a> — <a href="http://www.strasbourg-reor.org/index.php?newlang=french">Reprйsentation de l''Йglise Orthodoxe Russe (REOR) а Strasbourg.</a></li>

	<br/>
	<p>Notre banniere:<br/><br/>
    <img alt="" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c4bfc12fb157554d72d80d23ae591719aa391672edc0da6eeb7f3c0f9d4ff3f1.gif"/><br/><br/>
    Code:<br/>
    <pre>	    &lt;a href="http://www.derzhavnaya.spb.ru/" target="_blank"&gt;&lt;img src="http://www.derzhavnaya.spb.ru/img/derzhavnaya_banner_88x31.gif" width=88 heigh=31 border=0 alt="Paroisse Notre Dame Souveraine  a Saint-Petersbourg" title="Paroisse Notre Dame Souveraine  а Saint-Pйtersbourg"&gt;&lt;/a&gt;
    </pre>


</p></ul>','fr');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/5519d82b9133a542','links-derzhavnaya.html','8fe660a28a3c809353aebb83ec5c38784f0ef9b11dcb850159f51ff69afc9cf4','Храмы Державной иконы Божией Матери','<h3>ПОЛЕЗНЫЕ ССЫЛКИ</h3>

	<h4>Сайты храмов Державной иконы Божией Матери и Интернет-странички о них:</h4>

	<li><a href="/"><img alt="Храм Державной иконы Божией Матери в детском центре Гелиос" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c4bfc12fb157554d72d80d23ae591719aa391672edc0da6eeb7f3c0f9d4ff3f1.gif"/></a> - официальный сайт нашего храма иконы Божией Матери "Державная", расположенного в Санкт-Петербурге, в детском Центре "Гелиос". Сайт на русском, английском и французском языках.
<br/><br/>
</li><li><a href="http://derzhavnaja.orthodoxy.ru/"><span>Храм Державной в Крыму</span></a> - Храм Державной иконы Божией Матери в с. Андреевка Нахимовского р-на г. Севастополя. У этого храма в Крыму есть и <a href="http://orthodox.sf.ukrtel.net/xram/sevast/derjavn1.htm">другой сайт</a>. Последние 3 года община храма создает сезонный благотворительный приют для детей-сирот и спинальных инвалидов.
<br/><br/>
</li><li><a href="http://derzhavnaya.ru/"><span></span></a> - Храм Державной иконы Божией Матери в Чертанове (Москва). К этому храму у нас было <a href="/gallery/album-82706a4d96f28acc">паломничество в 2005 г.</a>
	<br/><br/>
	</li><li><a href="http://svpanteleimon.bip.ru/Str.htm"><span></span></a> - Храм Державной иконы Божией Матери прихода св. влкм. и целителя Пантелеимона-на-Ручье в Санкт-Петербурге. Предназначен для отправления религиозных нужд инвалидов–опорников.
	<br/><br/>
	</li><li><a href="http://derzhavnaya.info/">Храм Державной иконы Божией Матери пос. Кратово (г. Жуковский) Московской епархии</a> - этот сайт посвящен храму в честь Державной иконы Божией Матери с приделами Царя-мученика Николая и Всех святых, в земле Российской просиявших.
	<br/><br/>
	</li><li><a href="http://www.derjavnaya.net/derjavnaya/">Приход церкви Державной иконы Божией Матери Манхеттенской епархии Русской Православной Церкви за границей</a> - сайт прихода церкви Державной иконы Божией Матери Манхеттенской епархии РПЦЗ в г. Шарлотте, штата Северная Каролина (США), который еще не имеет собственного здания храма (информация по данным на 2009 г.). Сайт на русском и английском языках.
	<br/><br/>
	</li><li><a href="http://www.ndsouveraine.fr/">Храм Державной иконы Божией Матери в Шавилле (Франция)</a> - сайт храма Русского Экзархата Константинопольского Патриархата под Парижем (на французском языке).
	<br/><br/>
	</li><li><a href="http://www.xxc.ru/complex/chapel/index.htm">Часовня Державной иконы Божией Матери у храма Христа-Спасителя в Москве</a> - страничка о часовне Державной иконы Божией Матери на сайте храма Христа-Спасителя. Мы неоднократно приезжали помолиться к этой часовне (см., напр., <a href="/gallery/album-9dde71d9016a1b3b">здесь</a> и <a href="/gallery/album-f20e89696be13b57">здесь</a>).
	<br/><br/>
	</li><li><a href="http://kazan.eparhia.ru/temples/poblagochiniym/leninogorskii/dergavnoyikoni/">Храм Державной иконы Божией Матери в с. Сосновка Казанской епархии</a> - страничка, расказывающая об этом храме.
	<br/><br/>
	</li><li><a href="http://news.sobor.by/hram_novinki.htm">Храм Державной иконы Божией Матери в Свято-Елизаветинском женском монастыре в Минске (Белоруссия)</a> - информационная страничка с фотографиями об освящении монастырского храма митрополитом Минским и слуцким Филаретом.
	<br/><br/>
	</li><li><a href="http://www.temples.ru/card.php?ID=7436"><span></span> Храм Державной иконы Божией Матери в поселке Новый Крым города Перми</a> - страничка о церкви в Перми.
	<br/><br/>
	</li><li><a href="http://www.cultinfo.ru/home/0913/15.htm">Храм Державной иконы Божией Матери в г. Сокол вологодской области</a> - информационная страничка о строящемся Православном комплексе "Храм Иконы Божией Матери "Державная" в г. Соколе.
	<br/><br/>
	</li><li><a href="http://wikimapia.org/1706745/ru/%D0%A6%D0%B5%D1%80%D0%BA%D0%BE%D0%B2%D1%8C-%D0%98%D0%BA%D0%BE%D0%BD%D1%8B-%D0%91%D0%BE%D0%B6%D0%B8%D0%B5%D0%B9-%D0%9C%D0%B0%D1%82%D0%B5%D1%80%D0%B8-%D0%94%D0%B5%D1%80%D0%B6%D0%B0%D0%B2%D0%BD%D0%B0%D1%8F-%D0%BF%D1%80%D0%B8-%D0%A0%D0%BE%D1%81%D1%81%D0%B8%D0%B9%D1%81%D0%BA%D0%BE%D0%BC-%D0%94%D0%B2%D0%BE%D1%80%D1%8F%D0%BD%D1%81%D0%BA%D0%BE%D0%BC-%D1%81%D0%BE%D0%B1%D1%80%D0%B0%D0%BD%D0%B8%D0%B8">Храм Державной иконы Божией Матери при Российском Дворянском собрании (Москва)</a> - краткая информация о домовом храме в левом флигеле бывш. городской усадьбы Голицыных-Вяземского-Долгоруких.
	<br/><br/>


	<p>Если вы знаете еще странички, посвященные храмам Державной иконы Божией Матери, сообщите нам: мы разместим о них информацию на этой страничке.

    </p><p>Также мы будем весьма признательны, если Вы разместите на своей странице нашу кнопку.<br/><br/>
    <img alt="" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c4bfc12fb157554d72d80d23ae591719aa391672edc0da6eeb7f3c0f9d4ff3f1.gif"/><br/><br/>
    Код кнопки Вы можете получить здесь:<br/>
    <pre>&lt;a href="http://www.derzhavnaya.spb.ru/" target="_blank"&gt;&lt;img src="http://www.derzhavnaya.spb.ru/img/derzhavnaya_banner_88x31.gif" width=88 heigh=31 border=0 alt="Храм Державной иконы Божией Матери в детском центре Гелиос" title="Храм Державной иконы Божией Матери в детском центре Гелиос"&gt;&lt;/a&gt;
    </pre>


</p></li>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/368e84a240ec40a7','links-spb.html','071daf1999130c9bc081dafab28490474f6279ba1b4efb1d020b0e1bd2b6b856','Православные сайты Санкт-Петербурга','<h3>ПОЛЕЗНЫЕ ССЫЛКИ</h3>

	<h4>Сайты некоторых храмов и монастырей Санкт-Петербургской епархии:</h4>

	<li><a href="http://www.soldier-church.narod.ru/start.htm">храм св. мчч. Адриана и Наталии в Старо-Паново.</a>
	</li><li><a href="http://www.lavra.spb.ru/">Александро-Невская лавра</a> - официальный сайт Свято-Троицкой Александро-Невской Лавры.
	</li><li><a href="http://www.svirskoe.ru/">Александро-Свирский мужской монастырь</a> - официальный сайт Свято-Троицкого Александра Свирского мужского монастыря, в котором мы побывали 12 сентября 2005 г. (см. <a href="/gallery">"Фотогалерею"</a>).
	</li><li><a href="http://www.hram.sp.ru/">Андреевский собор.</a>

	</li><li><a href="http://www.sergievo.ru/">приход храма св. прпмч. Андрея Критского</a> - в приход помимо храма св. Андрея Критского в пос. Володарский (Сергиево) входят церковь во имя иконы Божией Матери "Всех скорбящих Радосте" (там же), Покровская церковь при городской больнице №15, а также сестричество во имя св. прпмцц. вел. кн. Елизаветы и инокини Варвары и братство трезвости.

	</li><li><a href="http://www.hramblag.narod.ru/">Благовещенский храм.</a>

	</li><li><a href="http://vedeno-oyatski.narod.ru/">Введено-Оятский женский монастырь</a> - сайт женского монастыря, в котором мы побывали 12 сентября 2005 г. (см. <a href="/gallery">"Фотогалерею"</a>).
	</li><li><a href="http://www.vladimirsobor.spb.ru/">Владимирский собор</a> - сайт собора Владимирской иконы Божией Матери.

	</li><li><a href="http://www.rogatka.orthodoxy.ru/">Храм св.вмч. Георгия Победоносца на Средней Рогатке.</a>

	</li><li><a href="http://www.izm.orthodoxy.ru/">Измаиловский собор</a> - сайт Свято-Троицкого Измаиловского собора.
	</li><li><a href="http://www.irina-hram.ru">Храм св. Ирины</a> - сайт храма св. Ирины в Волгово - единственный собственно Ирининский храм в России.
	</li><li><a href="http://www.cathedral.ru/">Исаакиевский собор.</a>

	</li><li><a href="http://www.kazansky.ru/main.php">Казанский кафедральный собор.</a>
	</li><li><a href="http://www.terijoki.spb.ru/orthodox/index.php">Храм Казанской Иконы Божией Матери в Зеленогорске.</a>
	</li><li><a href="http://www.kvsobor.orthodoxy.ru/">Князь-Владимирский собор.</a>
	</li><li><a href="http://www.konevets.spb.ru/">Коневский Рождество-Богородичный мужской монастырь</a> - официальный сайт монастыря, который находится  на острове Коневец в северо-западной части Ладожского озера.

	</li><li><a href="http://www.hramkotly.spb.ru/">Никольская церковь в с. Котлы и источник в Пиллово.</a>

	</li><li><a href="http://orthodoxrus.narod.ru/">Подворье Оптиной пустыни в Санкт-Петербурге</a> - официальный сайт храма Успения Пресвятой Богородицы подворья Оптиной Пустыни.
	</li><li><a href="http://www.relicofrussia.mail15.com/">Православный Ораниенбаум</a> - сайт, расказывающий о некоторых храмах г. Ораниенбаума (Ломоносова), в частности, о церкви <a href="/lib/read/text-c084e4f0ca36ba2a">свт. Спиридона Тримифунтского</a>, которую мы посещали в декабре 2004 и декабре 2005 гг. (см. <a href="/gallery">"Фотогалерею"</a>).

	</li><li><a href="http://svpanteleimon.bip.ru/">Приход Св. влкмч и целит. Пантелеимона-на-Ручье.</a>
	</li><li><a href="http://vocerkovlenie.narod.ru/"><span>ВОЦЕРКОВЛЕНИЕ - православный просветительский сайт храма свв. апп. Петра и Павла (пос. Сиверский, Санкт-Петербургская митрополия)</span></a> - православный просветительский сайт храма свв. апп. Петра и Павла (пос. Сиверский).
	</li><li><a href="http://pokrov.gatchina.ru/">Покровский собор г. Гатчина.</a>
	</li><li><a href="http://post.telegraph.spb.ru/users/gena/">Церковь Покрова Пресвятой Богородицы в Мариенбурге</a>, где мы побывали 3 июня 2005 г. (см. <a href="/gallery">"Фотогалерею"</a>).
	</li><li><a href="http://www.serafimovskoe.netru.net/">Храм преподобного Серафима Саровского на Серафимовском кладбище, где служит о. Василий Ермаков.</a>
	</li><li><a href="http://www.podvorje.orthodoxy.ru/frame.htm">Храм преподобного Серафима Саровского в Старом Петергофе.</a>
	</li><li><a href="http://st-xenia.spb.ru/">Храм Смоленской иконы Божией Матери и часовня святой блаженной Ксении Петербургской.</a>

	</li><li><a href="http://www.tervenichi.narod.ru/">Тервеничевский женский монастырь</a> - Сайт Покрово-Тервенического женского монастыря, Одной из самых молодых обителей на Руси.
	</li><li><a href="http://www.tbum.org/">Тихвинский Богородичный Успенский монастырь.</a>
	</li><li><a href="http://www.izm.orthodoxy.ru/">Троицкий Измайловский собор.</a>

    <p>Также мы будем весьма признательны, если Вы разместите на своей странице нашу кнопку.<br/><br/>
    <img alt="" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c4bfc12fb157554d72d80d23ae591719aa391672edc0da6eeb7f3c0f9d4ff3f1.gif"/><br/><br/>
    Код кнопки Вы можете получить здесь:<br/>
    <pre>&lt;a href="http://www.derzhavnaya.spb.ru/" target="_blank"&gt;&lt;img src="http://www.derzhavnaya.spb.ru/img/derzhavnaya_banner_88x31.gif" width=88 heigh=31 border=0 alt="Храм Державной иконы Божией Матери при детском центре Гелиос" title="Храм Державной иконы Божией Матери при детском центре Гелиос"&gt;&lt;/a&gt;
    </pre>


</p></li>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/8f355253dce64f17','links.html','5d1309f3af399e4a97653398bd6e9500ec8d710413ece4bad34d7899e0af5359','Полезные ссылки','<h3>ПОЛЕЗНЫЕ ССЫЛКИ</h3>
<ul>



	<li><a href="http://www.mospat.ru/"><span>Официальный Web-сервер Русской Православной Церкви</span></a> — <a href="http://www.mospat.ru/">Официальный Web-сервер Русской Православной Церкви.</a></li>
	<p>
	</p><li><a href="http://www.mitropolia-spb.ru/"><span>Санкт-Петербургская митрополия - официальный сайт</span></a> — <a href="http://www.mitropolia-spb.ru">Официальный сайт Санкт-Петербургской митрополии Русской Православной Церкви.</a></li>
	<p>
	</p><li><a href="http://www.sourozh.org/index_ru.htm">Сайт Сурожской епархии Русской Православной Церкви.</a></li>
	<p>
	</p><li><a href="http://www.pskovo-pechersky-monastery.ru/">Сайт Псково-Печерского Свято-Успенского мужского монастыря.</a></li>
	<p>
	</p><li><a href="http://spas-priluky.narod.ru/">Спасо-Прилуцкий Димитриев мужской монастырь.</a></li>
	<p>
	</p><li><a href="http://web.petrsu.ru/~vazhe/">Важеозерский Спасо-Преображенский мужской монастырь.</a></li>
	<p>
	</p><li><a href="http://siya.aonb.ru:82/index.php?num=512">Живоначальной Троицы Антониево-Сийский мужской монастырь.</a></li>
	<p>
	</p><li><a href="http://ermakov.orthost.ru">Сайт известного петербургского священника Василия Ермакова, почившего в 2007 г.</a></li>
	<p>
	</p><li><a href="http://www.portal-slovo.ru/rus/45/47/">Проповеди архимандрита Иоанна (Крестьянкина) </a> — Проповеди почившего в 2006 г. архимандрита Иоанна (Крестьянкина), произнесенные в разные годы, на православном образовательном медиапортале "Слово" в форматах RealAudio и MP3.</li>
	<p>
	</p><li><a href="http://www.kuraev.ru">Сайт известного современного миссионера-богослова диакона Андрея Кураева.</a></li>
	<p>
	</p><li><a href="http://www.pravoslavie.ru"><span>Православие.Ru</span></a> — <a href="http://www.pravoslavie.ru">Православие.ru.</a></li>
	<p>
	</p><li><a href="http://www.ikonostas.ru/">Иконостас.ру</a> — Иконописная мастерская Митрофановых.</li>
	<li><a href="http://www.interfax-religion.ru/">Портал Интерфакс-Религия.</a></li>
	<p>
	</p><li><a href="http://www.ioann.ru"><span>Иоанн. Сайт для ищущих...</span></a> — "Иоанн. Сайт для ищущих...". На этом сайте рецепты самые действенные, проверенные тысячелетиями, многими миллионами жизней. Авторы цитат большей частью - православные святые, а также священники, редко врачи и писатели. Эти люди руководствовались Божьим словом, собственным опытом каждодневной духовной борьбы и помощи людям.</li>
	<p>
	</p><li><a href="http://www.ioann.ru/hram/"><span>Восстановление храмов</span></a> — Список храмов и монастырей, нуждающихся в восстановлении и помощи. В основном, в России, а также на Украине, в Казахстане, Латвии, Словакии. Сообщены адреса и возможность проживания.</li>
	<p>
	</p><li><a href="http://www.interfax-religion.ru/kosovo/"><span>трагедия Косово</span></a> — <a href="http://www.interfax-religion.ru/kosovo/"> Галерея косовских храмов - какими они были до разрушения и во что превратились теперь. Возможно, эти кадры красноречивее любых слов расскажут о трагедии одного из крупнейших европейских народов, которая странным образом оказалась в стороне от мировых новостей.</a></li>
	<p>
	</p><li><a href="http://www.strasbourg-reor.org/"><span></span></a> — <a href="http://www.strasbourg-reor.org/"> Представительство Русской Православной Церкви в Страсбурге.</a></li>
	<p>
	</p><li><a href="http://www.velikoretsky-hod.ru/">Великорецкий крестный ход</a> — Сайт, посвященный знаменитому Великорецкому крестному ходу.</li>
	<p>


	</p><h4>Сайты, на которых можно найти ноты, аудиозаписи духовной музыки и публикации о ней:</h4>

	<li><a href="http://kryloshanin.narod.ru/"><span>КРЫЛОШАНИНЪ. Страницы для любителей древнего православного церковного пения</span></a> —  <a href="http://kryloshanin.narod.ru">Сайт "Крылошанин" - страницы для любителей древнего православного церковного пения.</a></li>
	<p>
	</p><li><a href="http://www.canto.ru"><span>Сайт о древне-церковной певческой культуре.</span></a>  "Вечерняя песнь" — сайт о древне-церковной певческой культуре.
	<p>
	</p></li><li><a href="http://www.canto.ru/oldpenie/">Сайт Общества Любителей древнерусского (церковного) пения во имя свт. Иова, патр. Московского и всея Руси.</a>
	<p>
	</p></li><li><a href="http://www.oko.mrezha.ru/">Дьячье око</a> — Web-Страница о знаменном распеве.
	<p>
	</p></li><li><a href="http://znamen.ru/">Знаменный фонд</a> — сайт о знаменном распеве.
	<p>
	</p></li><li><a href="http://drevglas.narod.ru/">Древний глас</a> — Страница о традициях православного богослужения. Ноты. Звукозаписи. Публикации. Иконы.
	<p>
	</p></li><li><a href="http://notes.tarakanov.net/"><span>Нотный архив Бориса Тараканова</span></a> — <a href="http://notes.tarakanov.net/">Нотный архив Бориса Тараканова.</a></li>
	<p>

	</p><h4><a href="/archive/368e84a240ec40a7">Сайты храмов и монастырей Санкт-Петербургской епархии</a>.</h4>

	<h4>Сайты детский домов, приютов, о детях-сиротах и т.п.:</h4>

	<li><a href="http://www.patriarch-detyam.ru/index.php?fw=5">Предстоятель Русской Православной Церкви Алексий II - детям.</a>
	<p>
	</p></li><li><a href="http://www.miloserdie.ru/">Милосердие.ru</a>
	<p>
	</p></li><li><a href="http://www.letters-kids.narod.ru/">Пишите детям письма!</a>
	<p>
	</p></li><li><a href="http://bogovidec.ru"><span>Домовый храм в честь пророка и Боговидца Моисея</span></a> — сайт домового храма в честь пророка и Боговидца Моисея в Хотьковской школе-интернате для детей с тяжелыми нарушениями речи.

	<h4><a href="/archive/5519d82b9133a542">Сайты храмов Державной иконы Божией Матери</a>.</h4>
</li><li><a href="http://churchs.kiev.ua/"><span>Монастыри и храмы Киева</span>Монастыри и храмы Киева</a></li>
<br/><br/>
    <p>Также мы будем весьма признательны, если Вы разместите на своей странице нашу кнопку.<br/><br/>
    <img alt="" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c4bfc12fb157554d72d80d23ae591719aa391672edc0da6eeb7f3c0f9d4ff3f1.gif"/><br/><br/>
    Код кнопки Вы можете получить здесь:<br/>
    <pre>&lt;a href="http://www.derzhavnaya.spb.ru/" target="_blank"&gt;&lt;img src="http://www.derzhavnaya.spb.ru/img/derzhavnaya_banner_88x31.gif" width=88 heigh=31 border=0 alt="Храм Державной иконы Божией Матери при детском центре Гелиос" title="Храм Державной иконы Божией Матери при детском центре Гелиос"&gt;&lt;/a&gt;
    </pre>
<a href="http://www.korus-auto.spb.ru/"> </a>

</p></ul>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/e663029778c3cbf8','news/2004/09/tihvin250904.html','203a6fbf12bc89f5299a262bdf75e2c94d6df0f2156b0d934200786dadaca8fb','Паломничество к чудотворной  Тихвинской иконе и в Антониево-Дымский монастырь','<h5>НАШИ ПАЛОМНИЧЕСТВА</h5>
<h3>Паломничество к чудотворной  Тихвинской иконе и в Антониево-Дымский монастырь (25 сентября 2004 г.).</h3>
<br/>
<p>К этой поездке приход готовился с августа месяца. В конце июня - начале июля, когда чудотворная Тихвинская икона прибыла в Санкт-Петербург и затем в родной Тихвин, многие находились в отпусках, а те, кто оставался в городе, либо работали, либо смогли прикоснуться к святыни лишь на какое-то мгновенье – слишком много было желающих встретить Одигитрию, возвратившуюся в родные края. Желая спокойно, без суеты и спешки помолиться пред чудотворной иконой, прихожане и решили ехать тогда, когда пройдет первый ажиотаж. Конец сентября показался самым подходящим временем для этого.</p>
<p>Долго решался вопрос о дне недели, в который ехать. Поездка довольно дальняя: дорога в один только конец занимает около 4 часов. Поэтому надо было ехать на целый день. В будние дни большинство прихожан работает, в субботу же и воскресение - <a href="/schedule">службы</a>. Настоятель храма о. Димитрий ни Всенощное бдение, ни Литургию отменять не хотел, но в конце концов, в виду того, что собирался ехать практически весь приход и собирались ехать все-таки не на экскурсию, а на сугубое моление пред чудотворным образом, он согласился ехать в субботу.</p>
<p> Вечернюю службу все равно отслужили – накануне, в пятницу. Тогда же и помолились соборно о предстоящем путешествии. Отправились рано утром – в 7 часов. Думали поехать еще раньше, но так как часть прихожан-паломников живет в другом конце города, то им просто раньше было бы не добраться. (Дальше всех из паломников жила раба Божия Людмила. Ее дом находится в… Калининграде. В Санкт-Петербург она приехала на лечение и, узнав о предстоящей поездке, непременно захотела к нам присоединиться. Для этого ей пришлось ночевать при храме: она ограничена в передвижении и иначе бы не смогла вовремя приехать.)</p>
<p>До Тихвина добрались довольно быстро – за 3,5 часа. Для наших путеводов (на экскурсиях – экскурсоводы, в паломничестве – путеводы) это оказалось столь неожиданным (рассчитывали ехать часа 4), что свой рассказ о истории Тихвинской иконы они довести до конца не успели и заканчивали уже во время осмотра Успенского монастыря, в котором хранится <a href="/archive/e663029778c3cbf8">святыня</a>. Обязанности путеводов взяли на себя о. Димитрий и Владимир Васильевич Знахур, которые, совершая вместе с о. Геннадием Беловоловым паломничество в начале июля, сподобились встретить чудотворную икону при ее возвращении в Тихвин. Отцу Геннадию и отцу Димитрию тогда выпала честь нести икону от вокзала до монастыря, а Владимир Васильевич шел во главе этого крестного хода (фотографии об этом событии см. <a href="/gallery/album-7f81bdeb68dfd467"> здесь</a>).</p>

<p>В соборе мы дождались, когда предыдущая паломническая группа закончит свое моление (дожидались в совместной с ними молитве), а потом отслужили молебен с акафистом пред чудотворным образом Царицы Небесной…</p>

<p>Оказалось, что молились мы довольно долго, поэтому времени оставалось не так много, а мы еще хотели посетить Антониево-Дымский монастырь. Поэтому мы поспешили в автобус.</p>

<p>Антониево-Дымский монастырь сейчас скорее подворье Тихвинского Успенского монастыря, нежели отдельная обитель. Монастырь в советское время был основательно разрушен, и приходится воссоздавать его практически заново. Что не удалось разрушить – так это озеро, на котором молился прп. Антоний. К нему и спешат богомольцы, чтобы искупаться в святом месте и помолиться на камне, на котором несколько столетий назад предстоял пред Богом в молитве святой Антоний.</p>

<p>Окунуться в этом озере были желающие и среди наших паломников (одной из желающих уже минуло 70 лет!), несмотря на холодную погоду. Но время поджимало, поэтому решили обязательно приехать сюда еще раз и уж тогда…</p>

<p>На обратном пути делились впечатлениями от поездки, пели духовные песни, в общем, вернулись в город радостные и укрепленными духом, благодаря Бога и Его Пречистую Матерь за благодеяния, излитые на нас, грешных.</p>


<p>Фотографии с этого паломничества можно посмотреть <a href="/gallery/album-627dee88f2323785">здесь</a>.
</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/fa4a44bf57f15c19','news/2004/10/leuchino091004.html','d6d42bed093725c2ebfa454f6c4a10aa63d41d78fab8e53b03c5ff3faccc8819','Наши визиты : История Леушинского подворья в Санкт-Петербурге.','<h5>Новости</h5>
	<h2>Наши визиты</h2>
	<h2>История Леушинского подворья в Санкт-Петербурге (к 110-летию со дня основания и к храмовому празднику ап. Иоанна Богослова 9 октября 2004 г.)</h2>
	<br/>
	<p> Леушинский монастырь был основан в 1875 г. трудами игумении Таисии и помогавшей ей сестер. Так как материально обеспечить монастырь было крайне тяжело, то было решено приобрести в Санкт-Петербурге, тогдашней столице России, участок земли для постройки храма, чтобы приобретенные в нем пожертвования могли доставлять хотя бы малую поддержку монастырю.
	</p><p>После долгих поисков при молитвенном содействии праведного Иоанна Кронштадтского, без чьего благословения игумения Таисия ничего не предпринимала, в декабре 1891 г. она нашла место для храма – на Бассейной улице (ныне – ул. Некрасова). 16 мая следующего года последовало окончательное разрешение постройки церкви, закончено же строительство было осенью 1894 г.
	</p><p>21 ноября 1984 г. был освящен главный престол подворья – во имя апостола и евангелиста <a href="/lib/read/text-090407c883742e84">Иоанна Богослова</a>. В освящение участвовал и Кронштадтский пастырь. А первым настоятелем стал прот. Иоанн Орнатский – его племянник.
	</p><p>В течении последующих 3 лет были уплачены все долги по постройке подворья, и доходы стали поступать в пользу самой обители. Эти доходы составляли почти единственный источник для существования Леушинского монастыря.
	</p><p>После закрытия монастыря во время красного террора под видом прихода здесь долгое время существовал женский монастырь. 18 февраля 1932 г. были арестованы последние монахини, а здание подворья перешло в ведение психоневрологического диспансера…
	</p><p>В 1995 г. приснопамятный митр. Иоанн (Снычев) обратился к городским властям с просьбой о возвращении здания. Но только лишь в июле 2000 г. храм был возвращен Церкви (однако 1-ый этаж до сих пор не отдан).
	</p><p>2004 г. – юбилейный для Леушинского подворья: ему исполнилось 110 лет. Имея тесные духовные связи с этой общиной, прихожане храма Державной иконы Божией Матери при центре «Гелиос» не могли не прийти на храмовый праздник 9 октября. Фотографии об этом можно посмотреть <a href="/gallery/leushino-2004-10-09">здесь</a>.
	</p><p><i>По материалам книги «С.-Петербургское подворье Леушинского монастыря». – СПб., 2004.</i>




</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/8c83e9d58c9ffae2','news/2004/11/kamno.html','24e5f587ee481d9e8f00ea2f0edec2e1f3b622fbea652ea67e825694bf17b43c','О погосте Камно.','<h5>Паломничества</h5>
<h2>О погосте Камно.</h2>
<h4>Погост Камно и храм св.Георгия Победоносца</h4>
<p>Название погоста происходит от слова «камень», ибо по этой местности 10-12 тыс. лет назад прошел большой Валдайский ледник. В связи с этим образовалась река Каменка, у истоков которой и выстроено в древние времена городище. Оно находилось между двух русел, как бы на полуострове, высота склонов которого достигала более 10 м. Река была полноводной, и по ней ходили суда.
</p><p> Период расцвета городища приходится на VIII-Х вв. До упоминания Пскова в летописи жизнь здесь буквально «била ключом». Сохранилось предание, что недалеко от Камно находились владения княгини Ольги.
</p><p>Первые упоминания о Камно в летописи связаны со сражением в 1239 г., когда псковичи крепко «избили Литву на Камне».
</p><p> Спустя год немецкие рыцари с помощью предательства завладели Псковом, но уже в 1242 г. потерпели сокрушительное поражение на льду Чудского озера от дружин Александра Невского.
</p><p>В 1272 г. ливонцы вторглись в Псковскую землю и разграбили много окрестных деревень. О набеге стало известно псковскому князю Тимофею Довмонту. С небольшой дружиной он выехал к погосту Камно и разбил войско ливонцев. В 1407 г. произошло знаменитое «Каменское побоище» псковичей с ливонскими рыцарями.
</p><h4>Храм</h4>
<p>Храм построен в XV в. из местного камня-известняка. Но есть предположение, что церковь более старая. Князь Довмонт, любивший насаждать страну свою церквями, в память победы 1271 г. (23 апреля / 6 мая день св. Георгия) мог заложить на Камени церковь в честь этого святого.
</p><p>Св. Георгий Победоносец, как воин-победитель, воин-заступник, помогал жителям Камно в борьбе с врагами. Также святой является покровителем землепашества.
</p><p>В XIX веке к храму был пристроен придел в честь прп. Никандра – пустынножителя Псковского. Тогда же и возведена каменная ограда вокруг кладбища. С южной стороны стоит часовня-усыпальница в честь св. Николая Чудотворца.
</p><h4>Источники</h4>
<p>Местность вокруг погоста Камно богата источниками. С древних времен известны источники «12 апостолов», прор. Илии и прп. Никандра. На левом ручье реки Каменки находится источник прп. Никандра. По преданиям на камне, из-под которого вытекает источник, любил молиться прп. Никандр, путешествуя по святым местам. <a href="/archive/93bfcafe406a46c1">Отец Валентин Мордасов</a> тоже очень любил это место, тоже молился здесь, и может по молитвам праведников водичка с этого источника помогает в болезнях и скорбях. На этом месте стоит маленькая часовенка.
</p><p>Последнее время прославился исцелениями источник св. влкмч. Георгия Победоносца. Особое внимание на него никто не обращал, но со временем батюшка Валентин заметил, что некоторые прихожане хвалят воду из этого ключа и даже указывают на ее целебные свойства. И вот ручей расчистили, выстроили купальню. Получился настоящий источник. Отец Валентин освящал его по чину Иорданской купели. По молитвам о. Валентина водичка из источника помогает при различных болезнях суставов, ног, при телесных и духовных болезнях. Паломники рассказывают о множестве исцелений после купания в источнике.
</p><p><i>Материалы взяты из: «Храм святаго великомученика Георгия Победоносца погоста Камно».</i>
</p><p>О посещении этого святого места нашими прихожанами можно посмотреть <a href="/gallery/album-ca533244a888d82c">здесь.</a>
</p><p>О почившем в 1998 г. настоятеле храма протоиерее Валентине Мордасове можно прочитать <a href="/archive/93bfcafe406a46c1">здесь.</a>




</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/4c4ceebc78a95bda','news/2004/11/petchory.html','90936e43c2f0ab251a4a448376d64f6898132c80ea5b46499e339089f8f343ef','Успенский Псково-Печерский монастырь.','<h5>Паломничества</h5>
<h2>Успенский Псково-Печерский монастырь.</h2>
<br/>
<p>Псково-Печерский монастырь расположен в полусотне километров западнее Пскова и почти в 350 км на юго-запад от Санкт-Петербурга.
</p><p>Его создание началось когда-то с одинокой пещеры, вырытой более 550 лет назад (отсюда и название «Печоры»). Затем образовался «пещерный монастырь», который позднее был обнесен крепостной стеной. Монастырь получил название «Успенский» - в честь праздника Успения Божией Матери.
</p><p>Уже через полвека после своего образования монастырь являл собою видный духовный центр северо-запада Руси. Рядом с ним вскоре образовалась слобода, потом посад и, наконец, вырос целый город, получивший название Печор.
В связи с тем, что обитель располагалась в приграничной зоне, она была еще и форпостом древней Руси, оберегая не только души, но и тела русских христиан, сдерживая натиск ливонского ордена.
</p><p>В годы лютых испытаний, обрушившихся на Россию в XX веке, монастырь Божьей милостью был спасен от разорения и является одним из немногих на русской земле, не закрывавшимся ни разу за всю свою историю. Это позволило сохранить в обители древние духовные традиции, что чувствовалось и в советское время, чувствуется это и по сей день. Потому текут и текут сюда нескончаемым потоком паломники как из ближних и дальних пределов нашего Отечества, так и из-за рубежа.
Вот и прихожане нашего храма посетили это святое место 8 ноября 2004 г. Для кого-то это паломничество было первым знакомством с Псково-Печерским монастырем. Фотографии об этом можно событии посмотреть <a href="/gallery/album-ca533244a888d82c">здесь</a>.




</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/93bfcafe406a46c1','news/2004/11/valentin-mordasov.html','f6a0085190e3f148f73f7c9655bbc0281e1f3b6932cde703e47df982d266971d','О прот. Валентине Мордасове.','<h5>Паломничества</h5>
<h2>ПРОТОИЕРЕЙ ВАЛЕНТИН МОРДАСОВ (1930-1998 гг.)</h2>
<p>Священническая   деятельность молодого священника отца Валентина началась в 1953 г. Батюшка служил в разных приходах Псковской области. Распространял духовную литературу, ночами он делал выписки из духовных книг, заполняя десятки тетрадей наставлениями святых отцов. По его благословению переписывались каноны, акафисты, целые духовные книги. Раздавал святыню, духовные советы, занимался отчитками. Потянулся к нему народ за советом и молитвою. Это порождало зависть собратьев и ненависть со стороны безбожных властей. Власти предупреждали, чтобы жил как все, тихо. Под давлением властей перевели его на приход в Старый Изборск. Но опять потянулся народ. Здесь же батюшка стал использовать целительную силу святых источников. Поползли слухи о колдовстве, власти угрожали посадить. И снова батюшку переводят в другой приход, которым по воле Божией стал <a href="/archive/8c83e9d58c9ffae2">погост Камно</a>.
</p><p>12 лет батюшка был настоятелем церкви св. влкмч. и Победоносца Георгия. Истинный пастырь, врачеватель и наставник человеческих душ и сердец. К батюшке приезжали со всех концов России и ближнего зарубежья. По молитвам батюшки благополучно разрешались казавшиеся неразрешимыми проблемы,  исцелялись больные. Господь наделил отца Валентина даром прозорливости. Знали, что батюшка ничего просто так не скажет и не сделает. Батюшка считал, что особую силу воздействия слово пастыря имеет лишь тогда, когда он сам победил в себе ту страсть, которую врачует в ближнем. Исполняя пастырский долг, отец Валентин никогда не жалел себя. Будучи уже нездоров, он по 12 и более часов находился в храме. За 45 лет пастырского служения он ни единого раза не был в отпуске. Батюшка говорил, что священник неотлучно должен пребывать в своем приходе и быть готовым в любой момент дня и ночи исполнить свой долг: отслужить требу, напутствовать умирающего, дать мудрый духовный совет или просто утешить.

</p><p>Батюшка скрывал свои дарования, отзываясь о себе даже уничижительно. Долгое время окормлял несколько крупных православных издательств. Он был и цензором, и духовным отцом, и автором. Все, кто впервые появлялся у батюшки, получали весомый подарок, состоящий из нескольких, порой более десятка, духовных книг. Такую духовную милостыню Батюшка считал наиболее важной в деле служения ближним. «Главная цель пастыря - это спасение людей, вверенных его попечению». Был очень строг к себе, настоящий аскет в еде и в одежде, и в жилье. Батюшка очень любил людей, а через любовь жалел. Ведь сколько людей живут без Бога, а значит, что без любви, доброты.
</p><p>Ушел от нас протоиерей о. Валентин 19 июля 1998 г. Болезнь его была недолгой, он угас буквально на глазах, не успев никому стать в тягость но немощи своей. Умирал спокойно. Вечером батюшку соборовали и причастили Святых Тайн, прочитали канон на исход души, утром еще раз причастили. А в 10 часов утра душа отошла к Господу.
</p><p><i>Материалы взыты из: «Храм святаго великомученика Георгия Победоносца погоста Камно».</i>
</p><p>О посещении погоста Камно нашими прихожанами можно посмотреть <a href="/gallery/album-ca533244a888d82c">здесь.</a>
</p><p>О погосте Камно можно прочитать <a href="/archive/8c83e9d58c9ffae2">здесь.</a>

</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/5c3607411face68a','news/2005/1/conclusion.html','13335cc18e3382b4cafee971c44d24c6880c3208ba1ca669c934622726c42b5d','Заключительное пленарное заседание XIII Международных Рождественских образовательных чтений.','Остальные материалы с XIII Рождественских чтений можно посмотреть <a href="/lib/read/text-36aeb5e80611721b">здесь</a>.
<p> Фотографии с XIII Рождественских чтений можно посмотреть <a href="/gallery/album-2619d137c4dc8a66">здесь</a>.

</p><h2>XIII Международные Рождественские общеобразовательные чтения в Москве (23-29 января 2005 г.).</h2>
<h3>Заключительное пленарное заседание XIII Международных Рождественских образовательных чтений. </h3>

<p>Заключительное пленарное заседание XIII Международных Рождественских образовательных чтений состоялось 28 января в зале церковных соборов храма Христа Спасителя под председательством управляющего делами Московской патриархии митрополита Калужского и Боровского Климента (Капалина). Он вкратце рассказал о состоявшейся накануне встрече Патриарха Алексия II c представителями епархиальных отделов по религиозному образованию, в ходе которой им было предложено направлять свои предложения по тематике и организации следующих, XIV-х, Рождественских чтений.
</p><p>Далее участники заслушали сообщения об итогах работы секций. Все конкретные предложения, которых в этом году было много, встречались аплодисментами; многие из них были обобщены в ходе заседания и нашли отражение в итоговых документах Чтений.
</p><p>Представитель Отдела религиозного образования и катехизации Московского патриархата (ОРОК МП) Валерий Шлёнов зачитал <a href="/archive/02b917d0006dfa5b">текст Обращения участников Рождественских чтений к президенту РФ и председателям обеих палат парламента</a>. В нем выражается серьезная озабоченность по поводу духовно-нравственного и демографического кризиса в России, а также состояния системы образования и воспитания.  В документе содержится обоснование необходимости введения курса "Основы православной культуры" (ОПК) в учебных заведениях, а также настоятельная рекомендация законодательно закрепить меры по всесторонней поддержке православных духовных школ, признания ученых званий и степеней по специальности "Теология".
</p><p> Была выражена настоятельная просьба к власти о возобновлении деятельности координационного совета по взаимодействию Московского патриархата и министерства образования, так как сейчас этот совет не может функционировать из-за отказа нового руководства министерства признавать преемственность по отношению к прежнему. В обращении предлагаются также меры, способствующие решению демографических проблем: подготовка молодежи к семейной жизни, поддержка молодых и многодетных семей, защита нравственности и т.д.
</p><p>Второй итоговый документ - <a href="/archive/9dea4d0dbf880e6c">Обращение форума к клиру, мирянам и чадам Русской Православной Церкви (РПЦ)</a> зачитал зам. председателя ОВЦС МП прот. Всеволод Чаплин.
</p><p>На новом этапе, когда в основном уже восстановлены храмы и монастыри, главной задачей для людей Церкви является миссионерство, духовное просвещение в самых разных формах. Для этого необходимо развивать религиозное образование как важнейший приоритет церковной деятельности. Речь идет о признании за православными школами, гимназиями и детскими садами особого статуса, который должен быть отражен в Уставе РПЦ.
</p><p>Как рассказал сотрудник ОРОК МП священник Игорь Киреев, Патриарх Алексий II обещал, что эти изменения будут внесены на следующем Архиерейском Соборе. В документе говорится о развитии единой внутрицерковной системы религиозного образования; о совершенствовании подготовки и финансовой поддержке педагогических кадров для религиозного образования. Православные родители могут законными способами добиваться введения ОПК в рамках основной образовательной программы в регионах - для этого им нелишне объединяться в православные родительские клубы. В документе предлагается развивать взаимодействие епархиальных отделов религиозного образования с государственными образовательными учреждениями; усиливать духовно-просветительскую деятельность в детских домах, приютах, в армии и на флоте; создавать церковные центры поддержки семьи, материнства и детства.
</p><p>В итоговых докладах по секциям прозвучали отдельные предложения.
</p><p>Иерей Алексий Сысоев, ответственный за секцию "Воспитание в православной гимназии и семья", предлагал светским учебным заведениям принять разностороннюю помощь, которую преподаватели православных школ могли бы им оказать в подготовке курсов по ОПК. В его выступлении был остро поставлен вопрос о земельных участках и помещениях, где располагаются сейчас православные учебные заведения. Если срочно не пересмотреть законодательные поправки, лишающие эти учебные заведения государственного финансирования, то "можно все потерять".
</p><p>По словам ректора Православного Свято-Тихоновского гуманитарного университета прот. Владимира Воробьева, об этом недвусмысленно предупредил участников секции "Религиозное образование в высшей школе" председатель думского комитета по связям с общественными объединениями и религиозными организациями Серей Попов: "Новые законы будут приняты уже через 4 месяца. Если Церковь сейчас не прореагирует, не выскажет активно свои опасения, будет поздно", - сослался о. Владимир на слова С. Попова.
</p><p>Участников форума поддержал в своем выступлении известный педиатр и общественный деятель Леонид Рошаль. Говоря об очевидном "накате на социальную сферу", он также призвал соединить "голос всего народа" и Церкви, чтобы "нововведения шли в русле улучшения жизни, а не наоборот".
</p><p>С отчетами выступили также и другие руководители секций.
</p><p>После заключительного пленарного заседания был дан <a href="/gallery/album-4125f01f8e97d901">торжественный концерт</a><a href="/archive/5c3607411face68a">.



</a></p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/9dea4d0dbf880e6c','news/2005/1/deglise.html','bfcf25b6334445ce35d8e12a4acd0be541814bf1cc632cd0e463c4de44063280','Обращение участников XIII Международных Рождественских образовательных чтений к иерархам, клиру и мирянам Русской Православной Церкви.','Остальные материалы с XIII Рождественских чтений можно посмотреть <a href="/lib/read/text-36aeb5e80611721b">здесь</a>.
<p> Фотографии с XIII Рождественских чтений можно посмотреть <a href="/gallery/album-2619d137c4dc8a66">здесь</a>.

</p><h2>XIII Международные Рождественские общеобразовательные чтения в Москве (23-29 января 2005 г.).</h2>
<h3>Обращение участников XIII Международных Рождественских образовательных чтений к иерархам, клиру и мирянам Русской Православной Церкви.</h3>

<p>Духовное просвещение и образование - это важнейшая миссия Церкви, ибо, по слову Священного Писания, благовествование Христово "есть сила Божия ко спасению всякому верующему" (Рим 1.16). Святые подвижники распространяли веру Христову жизненным примером, руководствуясь словами апостола Павла: "Во всем показывай в себе образец добрых дел" (Тит 2.7). Исполняли они и заповедь учительства среди всех народов (Мф 28.19). Сегодня мы должны следовать их примеру, осуществляя учительное и миссионерское служение самыми разными способами: через систематическое образование, благовестие пастырей и мирян, совершаемое в приходах и вне их: в различных аудиториях, через средства массовой информации, книгоиздательскую и творческую деятельность.
</p><p>Участники чтений - архипастыри, пастыри, миряне - обращаются к своим собратьям по служению и церковной жизни.

</p><ol>
	<li>Развитие и укрепление религиозного образования должно стать важнейшим приоритетом церковной жизни и деятельности. Будущее нашей Церкви и наших народов во многом зависит от передачи молодым поколениям духовных традиций и православной веры. Образовательная, воспитательная и просветительская деятельность должна иметь предпочтительное значение перед задачами, которые были особенно насущны десять-пятнадцать лет назад, но сейчас в значительной степени выполнены: украшением храмов, благоустройством приходских зданий, организацией монастырской жизни. Особенно это актуально для крупных городов.
	</li><li>Мы должны уделять больше внимания созданию и развитию православных общеобразовательных школ и детских садов. Для защиты и поддержки православных школ со стороны Церкви назрела необходимость придать им особый церковный статус, отразив это в Уставе Русской Православной Церкви. Уже более 15 лет существуют воскресные школы, и за эти годы они приобрели опыт работы. Сегодня важен их переход на более высокий качественный уровень: воскресные школы должны стать более активными и деятельными, искать новые пути и формы работы с молодежью.
	</li><li>Необходимо развивать единую внутрицерковную систему религиозного образования как основу для просветительской и образовательной деятельности Церкви. С этой целью важно создавать штатные единицы ответственных за религиозное образование в епархиях, благочиниях и крупных приходах. Образовательную сферу нельзя считать "довеском" к другим сторонам церковной деятельности.
	</li><li>Насущной задачей Церкви сегодня является создание развитой православной педагогической среды, подготовка квалифицированных специалистов в этой сфере. Совершенно недопустима организация научной, учебной и просветительской работы на одном энтузиазме преподавателей, без сколько-нибудь значимого материального обеспечения. Невозможно создать систему религиозного образования, не вкладывая в это значительных средств.
	</li><li>Верующие люди должны добиваться реализации их законного права на обучение своих детей в государственных и муниципальных школах в соответствии с религиозными взглядами, исповедуемыми в их семьях. Нельзя соглашаться с тем, что детям навязывается безрелигиозная картина мира как "единственно научная". Родители имеют право и должны требовать от общеобразовательной школы обеспечить знакомство детей с основами православной культуры и духовности.
	</li><li>Родительские объединения и священнослужители, выступая от имени верующих, призваны добиваться введения преподавания в общеобразовательных школах своего региона положительных знаний о Православии и православной культуре в рамках основной образовательной программы. Для этого, в частности, необходимо подумать о создании православных родительских объединений. Следует использовать опыт ряда регионов Российской Федерации, где в государственных и муниципальных образовательных учреждениях в течение ряда лет успешно преподается учебный предмет "Основы православной культуры".
	</li><li>Для нормального преподавания православной культуры в государственных школах необходимо развивать взаимодействие епархий с государственными образовательными учреждениями и органами управления образованием в области подготовки педагогических кадров, разработки содержания образования, его учебно-методического обеспечения. Необходимо наладить координацию научно-педагогических и церковных структур, инициировать программы научно-педагогических исследований и экспериментов с участием светских и церковных образовательных центров, возобновить деятельность Координационного совета по взаимодействию между Министерством образования и науки и Церковью, а также развивать практику создания региональных церковно-светских координационных советов по образованию.
	</li><li>Необходимо значительно усилить духовно-просветительную деятельность в приютах, детских домах, в армии, на флоте, в местах заключения. Важно искать новые формы просветительской деятельности, привлекающие молодежь, в частности, детские телевизионные программы, различные формы организации досуга и так далее. Необходимо создавать церковные центры поддержки семьи, материнства и детства.
</li></ol>

<p>Мы призваны слагать наши труды в единое церковное дело, не допуская даже тени разобщенности и вредных для Церкви состязаний. Пусть нашими усилиями духовно преобразятся новые поколения наших соотечественников. Верим: именно так будет воссоздана Святая Русь.



</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/4b74b35369004ba0','news/2005/1/enfants.html','5cd084ddfbea3abec0e793bdabb9b8ee50232dcdf452098a8ef0ce85c9245960','Секция "Дети без родителей - общенациональная проблема".','Остальные материалы с XIII Рождественских чтений можно посмотреть <a href="/lib/read/text-36aeb5e80611721b">здесь</a>.
<p> Фотографии с XIII Рождественских чтений можно посмотреть <a href="/gallery/album-2619d137c4dc8a66">здесь</a>.

</p><h2>XIII Международные Рождественские общеобразовательные чтения в Москве (23-29 января 2005 г.).</h2>
<h3>Секция "Дети без родителей - общенациональная проблема" (25-26 января).</h3>

<p>Секция "Дети без родителей" - общенациональная проблема" проходила 25-26 января.
</p><p>Участники заседания обсудили вопросы нравственного и религиозного воспитания детей-сирот. Особое внимание было уделено проблеме определения воспитанников детских домов в семьи.
</p><p> "Каким бы ни был интернат, он никогда не заменит ребенку семьи", - подчеркнула в своем выступлении зам. директора московского детского дома №59 В. Спиваковская. Она рассказала об эксперименте по введению "патронатной формы воспитания", проводящемся в детском доме №59. Это нововведение позволяет семьям принять к себе сироту на определенный срок. Есть также форма "патроната" по праздничным и выходным дням. Оформить "патронат" значительно легче, чем усыновление. В то же время прием на "патронатное воспитание" может служить этапом, предшествующим усыновлению. Эта форма дает возможность потенциальным усыновителям ближе познакомиться с ребенком и принять трезвое решение о том, готовы ли они принять его в семью как полноправного члена.
</p><p>О подготовке родителей к усыновлению рассказала сотрудник благотворительного фонда "Приют детства" Г. Красницкая. Гостевой режим, в котором дети-сироты посещают семьи на этапе знакомства, помогает рассеять как иллюзии, так и страхи родителей. В помощь усыновителям фондом изданы брошюры, подробно описывающие процедуру усыновления и отвечающие на наиболее частые вопросы о генетической наследственности. Издается газета "Ау, родители!" Через интернет в фонде можно заказать компакт-диски, содержащие материалы по усыновлению, а также сказки и мультфильмы, помогающие родителям находить общий язык с принятым в семью ребенком.
</p><p>С докладом об особенностях психики детей-сирот и проблемах их религиозного воспитания выступила старший преподаватель Московского городского психолого-педагогического университета, научный сотрудник лаборатории "Психолого-социальных проблем профилактики безнадзорности и сиротства" А. Федорова. "Сироты очень внушаемы и легко соглашаются со всем, что им говорит взрослый, - сказала она. - При этом они ориентированы на внешние формы, за которыми может ничего не стоять". "Цель религиозного воспитания - живая молитва, живая вера и способность к самосовершенствованию".
</p><p>О семейной модели воспитания в детском доме рассказали в своих докладах директор детской деревни SOS (Томилино Московской обл.) Л. Митяев и директор Ковалевского детского дома (Костромская область), председатель совета директоров детских домов и интернатов Костромской области протоиерей Андрей Воронин.



</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/b1ca4470105d180a','news/2005/1/exposition300105.html','8f2d06f0ffe0bc8f98d611147e1b94ee6eab631d5299183436bf7c99ff6a02aa','Выставка "Православная Русь" (26-30 января 2005 г.).','<h2>III Общецерковная выставка "Православная Русь" (26-30 января 2005 г.).</h2>
<p>III Общецерковная выставка "Православная Русь" проходила в Москве с 26 по 30 января. В ней приняли участие 355 организаций из 60 городов России, Украины, Белоруссии и Германии. Основные разделы выставки: "современное служение Русской Православной Церкви", "Все для храма", "Хозяйственная деятельность монастырей и приходов Русской Православной Церкви", "Православный образ жизни". В дни работы выставки в выставочном центре "Гостиный двор" состоялись конференции, круглые столы и дискуссии по темам "4 ноября - национальный праздник России. Освобождение Москвы и России в 1612 году" "Семья - колыбель жизни", "Место православия в СМИ", "Дети без родителей", специальная программа, посвященная 60-летию победы в Великой Отечественной войне.
</p><p>Организаторы выставки - Отдел внешних церковных связей Московского Патриархата, выставочное объединение "Рестэк", Паломнический центр Московского Патриархата. Подготовку и проведение книжной выставки "Просвещение через книгу" осуществлял Издательский совет Русской Православной Церкви.
</p><p>30 января на церемонии закрытия III Общецерковной выставки "Православная Русь" более 120 ее участников были награждены почетными дипломами и бронзовыми памятными медалями. Перед вручением наград председатель Оргкомитета выставки глава Отдела внешних церковных связей Московского Патриархата митрополит Смоленский и Калиниградский Кирилл (Гундяев) отметил, что "в этом году выставка продвинулась во всех отношениях - по количеству участников, по стилю проведения, по оформлению".
</p><p>Награды из рук митр. Кирилла получили представители всех Синодальных учреждений Русской Православной Церкви, 35-ти представленных на выставке епархий, Троице-Сергиевой, Александро-Невской, Киево-Печерской Лавр, ставропигиальных монастырей, Московской Духовной академии и семинарии, Императорского Православного Палестинского общества, Государственной Третьяковской галереи.
</p><p>Также наград были удостоены художественно-производственное предприятие "Софрино", центр "Божий Дар", общество "Русский Афон", патриаршие мастерские "Кавида-К", иконописная мастерская "Александрия", Фонд святого всехвального апостола Андрея Первозванного, "Мастерские Юрия Федорова", "Мастерские Николая Балмасова", Ново-Тихвинский женский монастырь г. Екатеринбург, Аланский Свято-Успенский мужской монастырь, подворье Свято-Троицкой Сергиевой Лавры в Москве, журнал "Приход", общество "Радонеж" и другие участники выставки "Православная Русь".
</p><p>За участие в I Православной выставке-ярмарке "Просвещение через книгу" награждены Федеральное агентство по печати и массовым коммуникациям, Комитет по телекоммуникациям и СМИ правительства Москвы, Российский книжный союз, Союз писателей России, Синодальная библиотека Московского Патриархата, издательства "Олма-пресс", "Белый город", "Православная энциклопедия", "Правило веры", "Издательство Троице-Сергиевой Лавры" и другие. Почетными грамотами Издательского Совета Русской Православной Церкви были награждены Сергей Юрьевич Житенев, генеральный директор Паломнического центра Московского Патриархата, Анна Владимировна Балашова, заместитель генерального директора выставочного объединения "Рестэк", Торгово-Промышленная палата и газета "Книжное обозрение".
</p><p>В рамках торжественной церемонии закрытия III Общецерковной выставки "Православная Русь" в амфитеатре выставочного центра "Гостиный двор" состоялась премьера литературно-музыкальной театрализованной композиции "Время молчать, время говорить…". Композиция представлена московской государственной творческой мастерской под руководством Алексея Рыбникова совместно с хором храма во имя Святителя Николая при Третьяковской галерее под руководством Алексея Пузакова при участии народного артиста России Георгия Тараторкина и заслуженного артиста Валерия Сторожика.
</p><p> "Современная русская православная духовная музыка почти неизвестна широкой аудитории. Я рад, что в рамках проекта "Открытая сцена" она зазвучит в этом концерте и будет звучать в наших дальнейших программах. Мне кажется это очень важно для духовного состояния нашего общества" - сказал Алексей Рыбников перед началом концерта.
</p><p>Главная тема композиции - духовный поиск человека, прохождение испытаний, и обретение покоя в созерцательной молитве. Ее основа - стихи русских поэтов Ивана Бунина, Аполлона Майкова, Федора Глинки, Александра Сумарокова, графини Растопчиной и других. В композиции использованы музыкальные произведения современных композиторов протоиерея Николая Ведерникова, архиепископа Ионафана Херсонского и Таврического, Владимира Довганя и Алексея Рыбникова.
</p><p>Алексей Рыбников - народный артист России, автор музыки ко множеству кинофильмов, среди которых "Приключения Буратино", "Тот самый Мюнхгаузен", "Вам и не снилось" и опер "Юнона и Авось", "Звезда и смерть Хоакина Мурьеты", "Литургия оглашенных".
</p><p>Хор храма во имя Святителя Николая при Третьяковской галерее известен совместными постановками с народной артисткой РФ Аллой Демидовой "Страсти по Матфею" (музыка И.-С. Баха), "Книга Иова" (музыка Арво Пярта), "Поэма без героя" (текст Анны Ахматовой), которые состоялись в Большом зале московской Консерватории имени Чайковского.
</p><p>Премьера композиции "Время молчать, время говорить…" стала завершением культурной программы выставки "Православная Русь", в рамках которой состоялись концерты православных бардов, Московской капеллы мальчиков под управлением заслуженного деятеля искусств РФ Леонида Баклушина, камерного мужского хора "Пересвет" под руководством Дмитрия Юденкова, "Русской роговой капеллы", казачьего ансамбля "Белый камень". В концертной программе, посвященной 60-летию победы в Великой Отечественной войне, принял участие государственный ансамбль Министерства внутренних дел РФ под управлением генерал-майора Виктора Елисеева.

<br/><br/><br/>
Фотографии с церемонии закрытия выставки можно посмотреть <a href="/gallery/album-12eb4a7fee1fe421">здесь</a>.</p><p>
Фотографии с XIII Рождественских чтений, во время которых проходила выставка, можно посмотреть <a href="/gallery/album-2619d137c4dc8a66">здесь</a>.



</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/6bd4f9b12ad701ba','news/2005/1/famille.html','a69ac56bc0646529552af3ac55de54061922ec0c7c64863bd4f91048f4cde92e','Секция "Взаимодействие семьи и учреждений дошкольного образования".','Остальные материалы с XIII Рождественских чтений можно посмотреть <a href="/lib/read/text-36aeb5e80611721b">здесь</a>.
<p> Фотографии с XIII Рождественских чтений можно посмотреть <a href="/gallery/album-2619d137c4dc8a66">здесь</a>.

</p><h2>XIII Международные Рождественские общеобразовательные чтения в Москве (23-29 января 2005 г.).</h2>
<h3>Секция "Взаимодействие семьи и учреждений дошкольного образования" (25 января).</h3>

<p>Секция "Взаимодействие семьи и учреждений дошкольного образования" проходила в театре "Школа драматического искусства" 25 января 2005 г. Все участники секции благодарят руководителя, Анатолия Васильева и помощника режиссера Розанову Евгению Тихоновну за прекрасные условия для плодотворной работы секции, а также священника Димитрия Разинского и благочинного Ступинского района священника Олега Оводкова. Радует, что растет интерес к проблемам дошкольного воспитания и других священнослужителей, принявших участие в заседании.
</p><p>В работе секции приняло участие более 130 человек их разных регионов России, коллеги из Украины, Белоруссии и Литвы. Выступило около 20 человек.
</p><p>Основной спектр обсуждавшихся вопросов был посвящен проблемам взаимодействия семьи, дошкольных учреждений и церкви, поиску современных гибких форм привлечения семьи к воспитанию детей на ценностях православия. Подчеркивалась исключительная значимость для процесса воспитания дошкольного детства и необходимость объединения усилий Церкви и детского сада в духовно-нравственном воспитании дошкольников.
</p><p>На заседании секции были представлены разработанные и адаптированные программы и пособия, составляющие содержание разных форм работы с детьми и семьей. Заслуживают внимания и распространения программы "Руководство по подготовке родителей к рождению и воспитанию здорового ребенка" (Н.А. Гитильсон, Санкт-Петербург), Программа "Лад" (А.А. Кряко из московского семейного клуба "Рождество"), "Мамина школа" (разработка Л.П. Гладких) "Семейная гостиная" (разработка О.М. Потаповской), "Воспитание сказкой" (разработка Л.П. Гладких, И.П. Макеевой, М.Д. Чуриковой). Порадовало, что программа "Воспитание сказкой" находит применение в практике работы с детьми дошкольного возраста. Педагог-психолог Московского Центра психолого-педагогической реабилитации и коррекции Ирина Петровна Макеева представила научно обоснованный опыт использования сказки как средства личностного развития ребенка в семье и в детском саду.
</p><p>После проведения 30 занятий родители и педагоги отметили у всех детей развитие навыков произвольного поведения: внимательности, терпеливости, усердия, агрессивность исчезла у всех детей. У 70 %  детей достигается динамика в формировании социальных умений и навыков поведения: отзывчивость, общительность, дружелюбие, стремление делиться впечатлениями от услышанного, увиденного, прочувствованного, потребность радовать близких результатами своего труда.
</p><p>Участники секции единодушно восприняли основные принципы для разработки программ и пособий по взаимодействию с семьей:
</p><ul>
	<li>традиционный и всем известный и неотменяемый принцип возрастного и индивидуального воспитания детей;
	</li><li>принцип системности;
	</li><li>интерактивности;
	</li><li>культуросообразности;
	</li><li>принцип освоения педагогами, родителями и детьми ведущих ценностных ориентации, свойственных отечественному образу жизни;
	</li><li>принцип социо-культурной и психологической адаптивности содержания воспитательных программ и программ взаимодействия образовательных учреждений с семьей.
</li></ul>
<p>Эти принципы участники считают основополагающими в создании развивающейся динамичной системы "ребенок-воспитатель-родитель", различные характеристики которой могут варьироваться в зависимости от особенностей семьи, образовательного учреждения, детского сада, региона, социального заказа.
</p><p>Секция продолжила традицию прошлогодних заседаний, рассматривая духовно-нравственное воспитание в детском саду как основу возрождения отечественно культуры. В этом направлении своим опытом поделились специалисты из Санкт-Петербурга: советник Методического центра муниципального образования Пушкин-Павловск Лидия Ивановна Евстратова и заведующая детским садом Нинель Тимофеевна Бурень. Видеоматериалами было подкреплено выступление методиста из Челябинска Галины Григорьевны Феоктистовой. Был представлен многолетний региональный опыт работы г. Калининграда Еленой Юрьевной Афанасьевой - начальником отдела духовно-нравственного воспитания Управления образования г. Калининграда. Мы имели возможность проследить динамику охвата детских учреждений города духовно-нравственным воспитанием, становление системы преемственности детского сада с педагогическими институтами, организацию подготовки и повышения квалификации педагогических кадров центром, который оказывает и методическую помощь практическим работникам.
</p><p>Работа секции показала возрастающую роль научно-методического обоснования использования богатейшего педагогического потенциала отечественной православной педагогики, что было раскрыто в докладах Л.П. Гладких "Отечественная педагогическая культура как фактор укрепления духовно-нравственного здоровья семьи и детей и О.М. Потаповской "Духовно-нравственное воспитание детей и родителей: содержание, методики, новые формы организации".
</p><p>Традиционно на высоком профессиональном уровне и в атмосфере живого интереса прошли педагогические мастерские, посвященные организации и проведению Дня рождения и Дня Ангела в семье и дошкольном учреждении, а также игровой тренинг для родителей и педагогов. Актуальность второй мастерской дополнительно обусловлена тем, что игра вытесняется из детской жизни и утрачивает значение ведущей деятельности ребенка-дошкольника.
</p><p>Участники выразили тревогу и озабоченность по поводу массового внедрения в условиях рыночной экономики антипедагогических игр и игрушек, негативно влияющих на сознание и душу ребенка, в том числе, некоторых программ, используемых в детских садах.
</p><p>Участниками высказаны пожелания поднять на следующих заседаниях секции проблему подготовки педагогов по духовно-нравственного воспитанию в детских саду и обсудить пути решения.
</p><p>С целью решения этой проблемы на сегодня участники секции считают необходимым рекомендовать при заключении соглашений между епархиями и департаментами образования на местах включение пункта об открытия в средних высших педагогических учебных заведениях факультативов и специализаций по духовно-нравственному воспитанию дошкольников.
</p><p>Процесс подготовки специалистов образования сопровождающих духовно-нравственного воспитания детей, начиная с дошкольного возраста, является направлением не только самым актуальным в образовании, но и требующим серьезной государственной поддержки.
</p><p>Участники секции поддерживают предложения, которые прозвучали в выступлениях священников Игоря Киреева и Алексия Сысоева по вопросам воспитания и образования.
<br/><br/>
</p><p><i>Ведущий референт Отдела религиозного образования и катехизации РПЦ, куратор секции "Православное дошкольное воспитание" Алла Сергеевна Алексеева.</i>



</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/02b917d0006dfa5b','news/2005/1/gouvernement.html','e0ecffb1b22024e1093531be368d48ef3598fba9290a0fe8aef6706f96ad1a29','Обращение участников XIII Международных Рождественских образовательных чтений к Президенту Российской Федерации В.В. Путину, Председателю Совета Федерации Федерального Собрания Российской Федерации С.М. Миронову, Председателю Государственной Думы Федерального Собрания Российской Федерации Б. В. Грызлову, Председателю Правительства Российской Федерации М.Е. Фрадкову, органам законодательной и исполнительной власти субъектов Российской Федерации
.','Остальные материалы с XIII Рождественских чтений можно посмотреть <a href="/lib/read/text-36aeb5e80611721b">здесь</a>.
<p> Фотографии с XIII Рождественских чтений можно посмотреть <a href="/gallery/album-2619d137c4dc8a66">здесь</a>.

</p><h2>XIII Международные Рождественские общеобразовательные чтения в Москве (23-29 января 2005 г.).</h2>
<h3>Обращение участников XIII Международных Рождественских образовательных чтений к Президенту Российской Федерации В.В. Путину, Председателю Совета Федерации Федерального Собрания Российской Федерации С.М. Миронову, Председателю Государственной Думы Федерального Собрания Российской Федерации Б. В. Грызлову, Председателю Правительства Российской Федерации М.Е. Фрадкову, органам законодательной и исполнительной власти субъектов Российской Федерации.</h3>

<p> Состояние российского общества вызывает у нас глубокую тревогу. Невозможно далее откладывать разрешение таких насущных проблем, как демографический кризис, безнадзорность детей, алкоголизм и наркомания подростков и молодежи, оттесненность на обочину жизни многих пожилых людей, рост преступности, ничем не ограниченная пропаганда жестокости и разврата, цинизма и безнравственности.
</p><p> Утрата духовно-нравственных основ национальной жизни, потеря исторической и культурной преемственности крайне опасны. Экстремизм, грозящий стать одним из самых страшных бедствий XXI века, есть прямое продолжение и следствие пренебрежительного отношения к духовной сути человеческой личности.
</p><p> Одна из важнейших задач российской школы состоит в передаче лучшего достояния отечественной духовной культуры подрастающим поколениям. Школьники должны не только знакомиться с шедеврами русской литературы и искусства, но, прежде всего, обретать устойчивые нравственные ориентиры, усваивать основополагающие нормы достойной общественной жизни. Нельзя стать полноценным гражданином государства и членом общества, не зная, что данные Богом заповеди - "не убий", "не укради", "не прелюбодействуй" и другие - обязательны для всех, безотносительно к тому, верующий ты человек или неверующий. Стремление продолжать насильственное отделение культуры и образования от религии и от нравственных оснований жизни общества ведет к тому, что разрушается семья, вымирает народ, ослабевает государство. Ведь не может устоять общество, в котором грех превозносится в ущерб добродетели.
</p><p> От имени нескольких тысяч участников Рождественских чтений - представителей почти всех регионов России, а также Украины, Беларуси, других стран СНГ и дальнего зарубежья, педагогов, священнослужителей, ученых, деятелей культуры, представителей различных ветвей власти, политиков - обращаемся к вам, выражая озабоченность состоянием российского общества и системы образования, а также предлагая наше видение путей выхода из кризиса.

</p><ol>
	<li>Российская система образования нуждается в восстановлении культурной преемственности, возрождении воспитательных функций на основе отечественных традиций и духовно-нравственных ценностей. Сегодня школа не обеспечивает приобщения учащихся при получении общего образования к знаниям об истории, культуре и ценностях Православия. Православная традиция представлена совершенно неадекватно ее действительному значению в прошлом и в современной жизни российского общества, что препятствует духовно-нравственному, семейному, гражданскому и патриотическому воспитанию детей и молодежи. При совершенствовании российской системы образования необходимо включать в содержание государственных образовательных стандартов и программ знания о наследии и традициях отечественной духовной культуры, прежде всего культуры Православия.
	</li><li>В развитии и поддержке государства нуждаются все формы изучения религии и религиозной культуры народов России. Ведь знания, не соединенные с верой и нравственностью, слишком часто употребляются во зло. Реализация права граждан на углубленное изучение истории и культуры Православия в государственных и муниципальных школах сегодня особо востребовано обществом, ибо направлено на приобщение учащихся к богатствам национальной и мировой культуры, на воспитание ответственного семьянина, патриота и гражданина России, что соответствует фундаментальным целям и принципам государственной образовательной политики. Опыт многих регионов России, где успешно реализуются такого рода программы, показывает, что преподавание учебного предмета религиозно-культурологической направленности "Православная культура" содействует духовному воспитанию личности, формированию должного отношения к российскому историческому и культурному наследию. Этот предмет воспитывает ориентацию на нравственные ценности, противодействует распространению среди детей и молодежи насилия, жестокости, половой распущенности, социальной безответственности, помогает формированию личности, обладающей высокой гражданственностью. Безосновательны административные меры, запреты и ограничения на изучение истории и культуры Православия в российской общеобразовательной школе - это противоречит нормам российского законодательства и признанным Российской Федерацией международным актам в области прав человека.
	</li><li>Важно поддержать и активизировать разработку учебных и методических пособий для изучения православной культуры, а также подготовить нормативно-правовую базу, закрепляющую порядок преподавания в государственных и муниципальных образовательных учреждениях знаний о религиозной культуре в составе вариативной части образовательных программ в форме учебных курсов по выбору. Принцип светскости государства и государственной системы образования не должен трактоваться как запрет на изучение культурного и нравственного наследия традиционных религий в общедоступной государственно-общественной школе. Прямое обучение религии в государственных школах - наиболее распространенная практика в других светских странах.
	</li><li>Хотелось бы обратить внимание государственной власти на необходимость системных мер по поддержке негосударственных образовательных учреждений (организаций), реализующих образовательные программы в соответствии с государственными образовательными стандартами. Негосударственной школе, в том числе православным школам, гимназиям и лицеям, в которых верующие имеют возможность получать образование в соответствии со своими убеждениями, сегодня может быть нанесен большой ущерб, если на уровне федерального законодательства не будет  закреплена система мер их поддержки, принятая во всех цивилизованных странах.
	</li><li>При осуществлении реформ высшего и среднего образования важно помнить, что они не должны привести к ухудшению уровня образования нашего народа, к расслоению общества на тех, кто из-за бедности будет лишен доступа к знаниям, и тех, кому с детства будут гарантированы престижные дипломы. Нельзя разрушать классических фундаментальных основ русской средней и высшей школы, ее общедоступности и обращенности к человеку, особенно бедному и живущему вдалеке от больших городов. Смена форм собственности образовательных учреждений не должна привести к их уничтожению или к тотальному переводу их в категорию "элитных", малодоступных.
	</li><li>Считаем важным скорейшее решение вопроса о государственном признании существующей в России системы православной духовной школы, присуждаемых ею дипломов и ученых степеней.
	</li><li>Серьезную тревогу и озабоченность вызывает катастрофическое сокращение численности населения России. Демографический кризис не в последнюю очередь обусловлен духовными причинами, связанными с отходом людей от идеалов святости семейной жизни, чистоты отношений между мужчиной и женщиной, понимания высокой ценности человеческой жизни. Одна из причин демографического кризиса - насаждение в обществе стереотипов потребительского мировоззрения, попрание христианской морали с ее жертвенностью и устремленностью к высоким идеалам, забвение Бога и следование низменным инстинктам. В школьных программах необходимо предусмотреть воспитание такого отношения к сфере отношений между полами, которое укрепляло бы идеалы супружеской верности, целомудрия вне брака, неприятия разврата и безответственности в сексуальных отношениях.
	</li><li>Защищать и поддерживать семью - это прямая обязанность государства. Способствуя тому, чтобы молодые семьи не боялись заводить детей, общество и государство должны дать молодым семьям уверенность в будущем, в том числе оказывая им материальную поддержку. Государство должно способствовать тем программам, которые проводит Церковь по поддержке семьи.
	</li><li>Мы полагаем, что в целях обеспечения духовной безопасности нашей страны надлежит предусмотреть комплекс мер по защите нравственности, пропаганде отечественного культурного, духовно-нравственного наследия, исторических традиций и норм общественной жизни в сфере деятельности учреждений культуры и средств массовой информации. Все здоровые силы нашего Отечества должны активно противостоять пропаганде порока. Нас также тревожит проникновение в школу оккультных практик, суеверий, лженауки и прочих подобных явлений, эксплуатирующих духовный поиск человека в целях получения власти над ним.
	</li><li>В деле возрождения культуры и нравственных ценностей, воспитания молодежи необходимо партнерство власти и родителей, общественных и религиозных организаций, других институтов гражданского общества. Системное сотрудничество государства и Церкви в сфере образования и воспитания - условие выхода из кризиса, охватившего российскую школу. Одним из первых шагов видится возобновление работы Координационного совета во взаимодействию Министерства образования и науки с Русской Православной Церковью.
</li></ol>

<p>Только совместными усилиями Церкви, общества и государства можно справиться с негативными тенденциями нынешнего развития нашей страны. Надеемся, что все облеченные властью люди достойно исполнят свой долг перед Отечеством и народом.



</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/74f2b2e6731aaea2','news/2005/1/rok1.html','9db5f0c117362cc9800493a8e992221bafce72c2a412c91079865462b8b8fb1c','Секция "Православие и молодежная субкультура".','Остальные материалы с XIII Рождественских чтений можно посмотреть <a href="/lib/read/text-36aeb5e80611721b">здесь</a>.
<p> Фотографии с XIII Рождественских чтений можно посмотреть <a href="/gallery/album-2619d137c4dc8a66">здесь</a>.

</p><h2>XIII Международные Рождественские общеобразовательные чтения в Москве (23-29 января 2005 г.).</h2>
<h3>Секция "Православие и молодежная субкультура" (28 января).</h3>
<h4>Как проповедовать православие среди молодежи.</h4>
<p>Существенными организационными трудностями было отмечено заседание секции "Православие и молодежная субкультура", которое прошло в рамках XIII Международных Рождественских образовательных чтений 28 января в храме св. Татианы при МГУ. По словам настоятеля храма и одного из сопредседателей секции протоиерея Максима Козлова, организаторы Чтений уведомили его, что на заседание придет до 80 человек, однако в храме собралось в пять раз больше. Выразив радость по поводу такого интереса к проблематике секции, священник попросил извинить за причиненные неудобства.
</p><p>Мест всем не хватило, поэтому значительной части людей пришлось стоять в течение всего заседания, которое длилось почти 4 часа. Спустя полчаса после его начала настоятель также распорядился принести микрофон, усилитель и колонку - наличие этой техники, по словам о. Максима, изначально не предполагалось, поскольку слышимость в помещении, если оно не переполнено, вполне достаточная.
</p><p>В соответствии с программой Чтений первым выступил известный эксперт в области православного Интернета Михаил Моисеев. Его доклад был посвящен сетевым дневникам как средству православной миссии среди молодежи. Отметив, что виртуальное общение обезличено и не предполагает непосредственного контакта человека с человеком, докладчик призвал обратить этот недостаток в преимущество. "Действительно, ничто не может заменить непосредственного межличностного общения, - подчеркнул он. - Однако в начальной стадии, при установке контакта в обезличенной сети человек гораздо более открыт".
</p><p>По мнению Михаила Моисеева, в сетевых дневниках приватность и открытость не противоречат друг другу, а взаимно дополняют и хорошо сочетаются. "В сетевом дневнике, или, как его называют на Западе - "блоге" - можно увидеть очередное проявление глобализма, но гораздо более разумно заметить те преимущества, те положительные моменты, которые можно использовать в миссионерской деятельности, в проповеди православия посредством интернета", - подчеркнул докладчик. По его мнению, в отличие от форума или чата, который Михаил Моисеев назвал "сетевым базаром", сетевой дневник является синтетической формой общения, которая может сочетать живой опыт веры и простоту коммуникации. "Односторонняя подача информации, которую многие склонны считать недостатком, на самом деле для православной миссии является преимуществом, ибо мы проповедуем на своем ресурсе, не вторгаясь на чужую территорию".
</p><p>Отметив, что на большую часть действующих сетевых дневников лучше не заглядывать, поскольку они исполнены саморекламы, бесполезны и даже соблазнительны, Михаил Моисеев особо выделил те "блоги", которые ведутся священниками. "В результате такого общения бывают даже случаи обращения в православие", - добавил докладчик.
</p><p>Заключая свое выступление, он предостерег от опасности "распыления" во множестве контактов и подчеркнул, что ведение сетевого дневника требует постоянного присутствия, обновления и внимательного отношения ко всем, кто заинтересовался православием в Интернете.
</p><p>Особенностям и проблемам подростковой субкультуры был посвящен доклад исследователя Маргариты Федоровой (Москва), которая более 15 лет является сотрудником Дворца творчества молодежи в Перово. "Я работаю в основном с подростками до 16 лет и вижу нарастающие проблемы в их социализации", - сообщила Маргарита Федорова.
</p><p>Опираясь на исследование, проведенное по заказу мэрии в 2002 г. в Москве, докладчица обратила внимание собравшихся на несколько цифр, полученных в результате опроса более 4 тысяч школьников. В частности, в качестве главных интересов в своей жизни более 50% подростков назвали современную музыку, спорт, компьютеры и моду. В то же время в музыкальных школах, различных кружках и студиях проводят свободное время менее 20% подростков. "А ведь именно здесь проходит линия фронта за сохранение национальной культуры, и на этом фронте сражаются библиотекари, культурные работники, учителя, которые уже достигли почтенного возраста и которым нужна молодая смена", - подчеркнула Федорова. Она призвала молодых специалистов идти трудиться в эту сферу и создавать детские организации для нормального воспитания новых поколений.
</p><p>Преподаватель классической православной гимназии о. Андрей Близняк рассказал в своем сообщении о воздействии молодежной субкультуры на детей из православных семей. Обильно цитируя сочинения гимназистов, священник выразил сомнение в благотворности воздействия рок- и поп-музыки на молодое поколение. "Я работаю в православной гимназии уже 11-й год и вижу, какое влияние на детей оказывает современная молодежная субкультура", - отметил о. Андрей. По его мнению, заслуги в миссионерском служении, которые приписываются российскому року, сильно преувеличены.
</p><p>В ходе заседания секции выступили также диаконы Михаил Першин, Андрей Кураев, профессор Михаил Дунаев, священники Максим Козлов и Олег Стеняев, психолог Елена Медведева и др.



</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/a6d813e4e47023b3','news/2005/1/rok2.html','1a28a4683d35af30011a871865351f6ae2859f98db887a31ad954d52a91f14e0','Секция "Православие и молодежная субкультура".','Остальные материалы с XIII Рождественских чтений можно посмотреть <a href="/lib/read/text-36aeb5e80611721b">здесь</a>.
<p> Фотографии с XIII Рождественских чтений можно посмотреть <a href="/gallery/album-2619d137c4dc8a66">здесь</a>.

</p><h2>XIII Международные Рождественские общеобразовательные чтения в Москве (23-29 января 2005 г.).</h2>
<h3>Секция "Православие и молодежная субкультура" (28 января).</h3>
<h4>Молодежная субкультура стала предметом активной дискуссии священнослужителей.</h4>
<p>Молодежная субкультура стала предметом активной дискуссии священнослужителей.
</p><p>"Выступая перед ареопагом в Афинах, апостол Павел цитировал "хиты" своего времени, приводил примеры из культуры, значимые для греков", - сказал сотрудник Отдела по делам молодежи Московского Патриархата <b><a href="https://media.derzhavnaya.spb.ru/library/48af04d69611da1f604d211e597acae394be9a741edd0af30740412cec3b7319.jpg">диакон Михаил Першин</a></b>, выступая с докладом "Миссия в пространстве культуры" на заседании секции "Православие и молодежная субкультура", которое прошло в рамках XIII Международных Рождественских образовательных чтений 28 января в храме во имя святой мученицы Татианы при МГУ.
</p><p>Напомнив, что "Дух дышит, где хочет", докладчик призвал современных апологетов и миссионеров находить доброкачественные "зерна" в современной культуре, переосмыслять их и использовать в проповеди, как это сделал апостол Павел в Афинах.
</p><p>"Иконы ведь тоже не всегда были в Церкви, однако христианство нашло возможность выразить истину о воплотившемся Боге средствами живописи", - отметил диакон Михаил Першин. Он подчеркнул, что наряду с теми элементами, которые не могут быть приняты ни при каких обстоятельствах, в культуре есть символы, значимые для язычников, которые можно использовать в проповеди. "Отрицание культуры никогда не было свойственно христианству, потому что христианство не боится раствориться в культуре, оно осознает свою мощь", - продолжил докладчик.
</p><p>Что же касается русской рок-музыки, которая широко обсуждалась на заседании секции, то отец Михаил сравнил ее со "скорой помощью". "Наша задача - сертифицировать врачей этой "скорой помощи", - отметил он. - Я не призываю всех православных слушать русский рок, но для миссионеров очень важно находить зерна и изучать язык молодой субкультуры".
По мнению докладчика, рок в лучших своих песнях говорит вещи, о которых общество молчит. "Рок может быть мостом, связующим молодежь и Церковь", - завершил свое выступление отец Михаил Першин.
<br/><br/>
</p><p>"Все, что "плохо лежит", надо приватизировать, обратить в пользу Церкви", - такова, по мнению <b>диакона Андрея Кураева</b>, основная задача "агрессивного миссионерства". Об этом известный богослов и публицист заявил в своем докладе на заседании секции "Православие и молодежная субкультура", которое прошло в рамках XIII Международных Рождественских образовательных чтений 28 января в храме во имя святой мученицы Татианы при МГУ.
</p><p><a href="https://media.derzhavnaya.spb.ru/library/ce5da45b5521f0fdf5b9d0d64e1a3dd6cb94edb7077f5e4d2839a14b09d9fd7a.jpg">Андрей Кураев</a> считает, что один из самых ярких примеров - день святого Валентина, западная традиция празднования которого стремительно распространяется по России. Этот праздник, по мнению докладчика, "плохо лежит", и Церковь должна постараться извлечь из этого миссионерскую пользу. Валентин Итерамский - это православный святой, напомнил докладчик, и 14 февраля (хотя Русская Православная Церковь совершает его память совсем в другой день) тоже можно было бы служить молебен святому Валентину о умножении любви, разъясняя россиянам истинный смысл христианской любви и почитания святых.
</p><p>Он убежден, что миссионерская работа должна быть разнонаправленной. Отец Андрей, работающий преимущественно со студентами, подчеркнул, что кто-то должен проповедовать среди губернаторов, банкиров, бизнесменов - "Это круг ответственности архиереев", - сказал он.
</p><p>Отец Андрей Кураев отметил, что каждый человек живет в нескольких мирах - Церкви, науки, спорта. В этих мирах у него есть разные авторитеты: "Для кого-то в спорте авторитетом является Владислав Третьяк, в науке - профессор университета, в богословии - отец Артемий Владимиров". Докладчик призвал в миссионерской работе использовать обращение к тем авторитетам, которые весомы для данной социальной микросреды, и привел в пример священника Олега Стеняева, ведущего долгую, кропотливую работу с лидерами сектантских групп. "За лидером идет много людей, и мы можем наблюдать это торжество Православия в храме на Ордынке (где служит протоиерей Олег), когда сотни людей приходят в Церковь", - добавил диакон.
</p><p>Обратившись к традиции русского рока, докладчик охарактеризовал ее как "традицию пробуждения, традицию уколов совести", которую можно и нужно использовать в проповеди Православия. "Любая школа мысли, которая учит людей думать, будь то квантовая механика или сопромат, хороша в мире "промывания мозгов" и манипулирования сознанием", - отметил профессор богословия.
Он также рассказал о своей недавней беседе с управляющим делами Московского Патриархата митрополитом Климентом (Капалиным), в ходе которой иерарх напомнил о решении последнего Архиерейского собора Русской Православной Церкви активно использовать формы молодежной субкультуры в проповеди Православия.
<br/><br/>
</p><p>Выступавший вслед за диаконом Андреем Кураевым <b><a href="https://media.derzhavnaya.spb.ru/library/94910dbb954861237acba5d58bfa2d20bf8bdb7efdec3585bcc7c18bd4b0c41b.jpg">профессор Михаил Михаилович Дунаев</a></b> выразил принципиальное несогласие с его позицией и привел цитату из письма известного Псково-Печерского духовника архимандрита Иоанна Крестьянкина, который считал, что "пришедшие ко престолу от рок-музыки служить во спасение не могут".
</p><p>"Приватизировать то, что плохо лежит - очень рискованно", - считает Михаил Дунаев. По его мнению, существует триада "рок - секс - наркотики" как совокупность взаимно связанных пороков. Профессор отметил, что когда рок-музыка вливается в человека, то его эстетический рост останавливается и человек деградирует. "Я очень хотел бы ошибиться, но мне кажется, что через несколько лет у наших молодых священников будет звучать рок-"Херувимская"", - выразил опасение Михаил Дунаев, - "в то время как традиционная русская культура для многих - это просто "отстой"".
Отметив, что нынче в области культуры "предложение рождает спрос", докладчик назвал "преступлением перед национальной культурой" снижение эстетического уровня и формирование дурного вкуса у молодого поколения.
<br/><br/>
</p><p>"Обновленческая" попытка II Ватиканского Собора вновь привлечь людей в храмы путем "опускания" культуры "абсолютно провалилась", поэтому православным не стоит наступать на те же грабли, на которые наступила Католическая Церковь 40 лет назад. С таким предостережением выступил настоятель храма во имя святой мученицы Татианы при МГУ <b> <a href="https://media.derzhavnaya.spb.ru/library/c3a402872dbe261028e995fad0db3cd797621be70665864035d47a91fff1113c.jpg">протоиерей Максим Козлов</a></b>.
</p><p>Он отметил, что те люди, ради которых было произведено обновление и упрощение литургии, допущение в храмы национальных языков, "бубнов и тамтамов", в Церковь все равно массово не пришли, а традиционно настроенные католики также покинули Церковь, не принимая литургической реформы и прочих нововведений II Ватиканского Собора.
</p><p>Охарактеризовав себя как "священника-традиционалиста", протоиерей Максим поделился своими впечатлениями о допустимых и недопустимых методах проповеди в молодежной среде. Последовав рекомендации отца Сергия Булгакова "проверить свое мнение Преданием Церковным", настоятель храма во имя святой Татианы напомнил, что апостол Павел не использовал театра для проповеди христианства, святитель Иоанн Златоуст также не рекомендовал православным увлекаться театром, а святитель. Тихон Задонский говорил о невозможности для христиан участвовать в праздновании дня Ярилы.
</p><p>Докладчик поставил под сомнение возможность воцерковления всякой культуры, особенно субкультуры, напомнив, что <b>субкультура - это то, что находится "ниже культуры"</b>. "Я не думаю, что мы слишком оптимистично должны подходить к воцерковлению нашего общества, - продолжил протоиерей Максим Козлов. - Давайте не смешивать и не соединять несоединимых понятий!"
</p><p>Настоятель университетского храма выразил принципиальное несогласие с возможностью участия священников в концертах рок-музыки. "Скоро дело дойдет до массового участия клириков в рок-концертах, и тот, кто это начал, будет нести ответственность", - сказал протоиерей Максим, обращаясь к присутствовавшему на заседании диакону Андрей Кураеву, выступления которого предваряли несколько концертов Константина Кинчева и других музыкантов.
В качестве альтернатив рок-культуре священник привел церковное воспитание молодежи. "Если детей с малых лет приучать к церковному пению и классической музыке, то у них вырабатывается стойкий иммунитет к сегодняшней рок- и поп-музыке", - такое убеждение выразил протоиерей Максим в конце своего выступления.
<br/><br/>
</p><p>"Сегодня многие хотят загнать Церковь в гетто, в резервацию, однако, как известно, гетто кончается крематорием", - заявил известный православный миссионер <b><a href="https://media.derzhavnaya.spb.ru/library/6dd10bff220021cb4194a7dee4eaa84e298896ef3a2b7a451e677f0e0fb18b45.jpg">священник Олег Стеняев</a></b> во время своего выступления.
</p><p>Он выступил с решительным протестом против политики закрытости внутри церковной ограды. "Нам есть с чем идти к людям, и Патриарх Алексий неоднократно призывал выходить в мир, за пределы храма", - сказал протоиерей Олег. Он считает, что сегодня всего лишь "один процент населения нашей страны что-то понимает в христианстве". Приводя пример из Библии про доброго пастыря, который ради одной заблудшей овцы оставляет девяносто девять и идет ее спасать, священник подчеркнул, что в современной России "заблудилась не одна овца, а девяносто девять, сейчас речь идет не о заблудшей овце, а о заблудшей нации".
</p><p>Попытки остановить христианскую миссию основаны на непонимании библейских заповедей, отметил протоиерей Олег. "Мы должны идти в тюрьмы, к наркоманам, к нуждающимся без страха, ведь Христа тоже обвиняли в том, что он ест и пьет с мытарями и грешниками, - добавил священник. - Христос хорошо относился к сектантам: обратите внимание на его общение с самарянами, а ведь самаряне в те времена были классической сектой с альтернативным священством, святилищем, со своим Пятикнижием".
</p><p>По мнению докладчика, притчу о добром самарянине из Евангелия можно перевести на язык современности как "притчу о добром свидетеле Иеговы": "Православный священник, спеша на требы, пробежал мимо страдающего, и левит не остановился, спеша по своим делам, а вот свидетель Иеговы нашел время, чтобы помочь, перевязать раны, устроить в гостиницу".
</p><p>Современную миссиологию протоиерей Олег охарактеризовал как "тоталитарную", поскольку к сектантам она относится еще хуже, чем коммунисты к диссидентам. Напомнив, что Сын Человеческий пришел не губить, но спасать, причем спасать всех, а не избранных, докладчик привел в заключение своего выступления слова преподобного аввы Макария: "Худое слово делает добрых людей худыми, равно как и доброе слово делает худых людей добрыми".
В развернувшейся во время заседания дискуссии об использовании в православной проповеди среди молодежи рок-музыки протоиерей Олег решительно поддержал позицию диакона Андрея Кураева о возможности и необходимости миссионерства на рок-концертах.
<br/><br/>
</p><p>В целом, несмотря на бурную дискуссию и высказанные диаметрально противоположные мнения, встреча прошла в дружеской атмосфере (как заметил о. Максим Козлов, "никто никого даже не назвал хамом".



</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/341bbe5c469954ce','news/2005/3/icone-sacre.html','8bc374edc14e32d359911c18e10f409ca70302500704fd3243b8b860a4302ce9','Освящение храмовой иконы Божией Матери "Державная" (18 марта 2005 г.).','<h5>ФОТОГАЛЕРЕЯ</h5>
<h2> Освящение храмовой иконы Божией Матери "Державная" (18 марта 2005 г.).</h2>
<br/>
<p>21 ноября 2004 г. в нашем храме состоялся молебен на начало написание храмовой иконы. С тех пор практически за каждой службой звучало прошение об этом делании. Икону решено было писать по размерам явленной в Коломенском иконы. И более месяца ушло только на то, чтобы найти мастера и изготовить такую большую доску. Само же написание иконы длилось около 3 месяцев. Икона была написана как раз к престольному празднику - не к 15 марта, дню явления Державной иконы, а к 19-му числу, на которое по церковному Уставу переносился храмовый праздник в виду начала Великого поста. Если бы не это, то престольное торжество прошло бы еще без храмовой иконы. А так накануне храмового праздника крестным ходом, с пением молитвы Державному образу Божией Матери икона была перенесена из мастерской иконописца Сергия Говорова в наш храм и торжественно освящена перед Всенощным бдением.

</p><p> Фотографии с этого знаменательного события можно посмотреть <a href="/gallery/album-f8a6f6bd54b5f1b6">здесь</a>.


<br/>
<br/>


</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/e9e1dbb59c77572a','news/2005/4/foto-nagradi.html','d65902cc962157f029cd5ae759360e18fd07f099ed9e4d272f7d096a00b30711','Награждение клириков и мирян Санкт-Петербургской епархии (26 апреля 2005 г.).','<h5>ФОТОГАЛЕРЕЯ</h5>
<h2>Награждение клириков и мирян Санкт-Петербургской епархии (26 апреля 2005 г.).</h2>
<br/>

<div>
	<img alt="Митрополит Санкт-Петербургский и Ладожский Владимир. Казанский собор." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/49006be4b43f20fd8888c2392597b34ec4c7bfb387fb0fca6c6a77e8d51bb636.jpg"/><br/>
	Слово митрополита Санкт-Петербургского и Ладожского Владимира.
	<br/><br/>
	<img alt="Митрополит Санкт-Петербургский и Ладожский Владимир. Казанский собор." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/5e355fd0411fac9344e8b2cde4b0a18869e6a08d05c837c5f89de2d75afbcdde.jpg"/><br/>
	Слово митрополита Санкт-Петербургского и Ладожского Владимира.
	<br/><br/>
	<img alt="Казанский собор. Священник Алексий Балакай." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/8fd92eee4f45b751448165b5cd8ad6a2ed46e9c976cdb55ba83fe7679b53bef4.jpg"/><br/>
	Священник Алексий Балакай.
	<br/><br/>
	<img alt="Казанский собор. Священники Александр Хлебович, Димитрий Кулигин, Александр Дягилев." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/41dd1c409fb0f266c6cea1c73305f71ad46eb2f2543bd1af1afd77f0d86da92a.jpg"/><br/>
	Священники Александр Хлебович, Димитрий Кулигин, Александр Дягилев.
	<br/><br/>

</div>


<br/>
<br/>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/190303c89ea725fb','news/2005/4/nagradi.html','26b941a272ce1322d3fb6762d4178937576527a8a741d7b261036c7f6e7c41fb','Награждение клириков и мирян Санкт-Петербургской епархии (26 апреля 2005 г.).','<h2>Награждение клириков и мирян Санкт-Петербургской епархии (26 апреля 2005 г.).</h2>
<p>26 апреля 2005 года на Литургии Преждеосвященных Даров в Казанском кафедральном соборе состоялось награждение клириков и мирян Санкт-Петербургской епархии. Митрополит Санкт-Петербургский и Ладожский Владимир вручил архиерейские и патриаршие награды. </p>
<p>«Сегодня мы награждаем наших священников, которые много трудятся на благо Церкви, восстанавливают, возрождают церковную жизнь. Я знаю, каким сложным и трудным бывает подвиг священника, сколько приходится преодолевать преград, терпеть скорбей, разочарований, огорчений. Поэтому я всегда с такой радостью вручаю вам заслуженные награды. Я благодарю вас всех за ваше служение!», - сказал Владыка, обращаясь к духовенству епархии. </p>
<p>Также митрополит отметил: «В Церковь входят не только священнослужители, но и миряне. Некоторые из них далеки от нас, а некоторые участвуют в нашей жизни, разделяют наши скорби и радости, помогают восстанавливать храмы и монастыри, жертвуют иконы, заступаются за нас перед администрацией. Так они помогают нам делать то дело, на которое призвал нас Господь». После этого Владыка Владимир наградил Кулибабу Владимира Леонидовича, Вице-президента национальной безопасности, Серова Константина Николаевича, депутата Законодательного Собрания Санкт-Петербурга и Сташевского Василия Юревича, благотворителя Санкт-Петербургской епархии наградами Русской Православной Церкви за труды во славу Святой Церкви.</p>
<p> Информация с <a href="http://www.mitropolia-spb.ru/">сайта Санкт-Петербургской митрополии</a>.
</p><h1>.</h1>
<p>.
</p><p><a href="/archive/e9e1dbb59c77572a">Некоторые фотографии</a>.



</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/019af797d1093f99','news/2005/5/putilov-premier.html','4c8ff0d5ab8a84ec1e308d6a7866eb0e1c7db2d08c4b92bfc59d4fa96535c611','Путиловский храм.','<h5>Фотогалерея</h5>
<h2>1-ая служба во вновь открытом Путиловском храме</h2>

<br/>
<p>6 мая 2005 г., в день памяти святого великомученика Георгия Победоносца и мученицы царицы Александры, совпавший с пятницей Светлой седмицы, в нижнем храме во имя св. влкмч. Георгия состоялось первое богослужение во вновь открытом <a href="/lib/read/text-7e56eaacebb90f9e">Путиловском соборе</a>. В день престольного праздника был отслужен пасхальный водосвятный молебен и совершен крестный ход вокруг храма. На этой страничке представлены фотографии с этого эпохального события.
<br/>

</p><div>
	<img alt="Путиловский собор" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/814499072cf477e673e1f360c93b49c2d764faa0179f98f99cc01a40d0d3af89.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/e59b46765a23b664e7081777775949087d811c2994334d52c841337cf08e16c2.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/e59b46765a23b664e7081777775949087d811c2994334d52c841337cf08e16c2.jpg"/></a>
	<br/><br/>
	Собор вернули в плачевнейшем состоянии Великим постом. Небольшая община сделала все, чтобы привести хотя бы алтарную часть нижнего, Георгиевского, храма что называется в "Божеский вид". За считанные дни все было выметено и вычищено, а также преобретены престол, жертвенник, иконостас, необходимая церковная утварь... Так что, Бог даст, в скором времени здесь будет отслужена и первая Божественная Литургия.
	<br/><br/>

	<img alt="Путиловский собор" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/3e8fa8e33f8f3b1d099f524b5b275d0532158e2a5f84e35204ed63e762744940.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/53169aa307b484a35db0248b3e2d95b053b2f8a556845d1e7b8046181d662778.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/53169aa307b484a35db0248b3e2d95b053b2f8a556845d1e7b8046181d662778.jpg"/></a>
	<br/><br/>
	Хор готовится к молебну.
	<br/><br/>
	<img alt="Путиловский собор" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/3637d700d32fc9bd56a81ec23a9788bcd01e4fdef12250e7b595153c19b85acb.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/c339e2d06665a38a4950fba901779f633fc6a1d8a1879972f392536eeaa4d193.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c339e2d06665a38a4950fba901779f633fc6a1d8a1879972f392536eeaa4d193.jpg"/></a>
	<br/><br/>
	Начало молебна.
	<br/><br/>
	<img alt="Путиловский собор" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/bc9f7d28d7f4f98068083cc0f2673da126b4dd351c9fcc5d82b5d1c5dc0e3323.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/a942e8c8c0bd53564f8baf8c7073afb4daf586962d6907e5a2b6a35dde4588d6.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/a942e8c8c0bd53564f8baf8c7073afb4daf586962d6907e5a2b6a35dde4588d6.jpg"/></a>
	<br/><br/>
	"Тако да погибнут грешницы от лица Божия..."
	<br/><br/>
	<img alt="Путиловский собор" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/d08a0e61409359c6733df8a39a53f8dacbd2cfafdfe89aaad631eab492999fef.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/d3df52adc4d1f850bd71c703bf02771c4d361b1d9c80074b1bd8af38dcdcf07e.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/d3df52adc4d1f850bd71c703bf02771c4d361b1d9c80074b1bd8af38dcdcf07e.jpg"/></a>
	<br/><br/>
	Пение тропарей.
	<br/><br/>
	<img alt="Путиловский собор" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/b38e6a33bed7cdf155786a6cf58aa62f514ec5e62f7327a73b9e822c6d5cae1d.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/c58476fb7a11d4502b952b40ceefd8aace04a43ef4f19351d776ad4e0891abb2.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c58476fb7a11d4502b952b40ceefd8aace04a43ef4f19351d776ad4e0891abb2.jpg"/></a>
	<br/><br/>
	Диакон отец Николай.
	<br/><br/>
	<img alt="Путиловский собор" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/abbeb65b3a55a112daf40db96052860a1ecc52af22af05610cdf311a7e17ba59.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/273db0270ef67b40c49f0e6be7946406e065f3f68f010717f29b3b3601d3fe24.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/273db0270ef67b40c49f0e6be7946406e065f3f68f010717f29b3b3601d3fe24.jpg"/></a>
	<br/><br/>
	"Спаси, Го-о-споди...
	<br/><br/>
	<img alt="Путиловский собор. Священник Димитрий Кулигин." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/a7ef08270107966abb4bc87ca327796fa380ded337e5744f4ccd0e89feca1b3e.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/c0129dbb3f1776a4875e9a8145b310fe3fde695cda9c5d9688c983a8f6fd3b81.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c0129dbb3f1776a4875e9a8145b310fe3fde695cda9c5d9688c983a8f6fd3b81.jpg"/></a>
	<br/><br/>
	... лю-ди Твоя".
	<br/><br/>
	<img alt="Путиловский собор. Крестный ход." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/a4c8a3da6bcce681a1c4baa389bafc8f29d2c675c2af301ed2f78312115b7237.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/81dae3e05f53eba099cdd0e06cd0ae934bedc519f51a12d252837ee00c9ff026.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/81dae3e05f53eba099cdd0e06cd0ae934bedc519f51a12d252837ee00c9ff026.jpg"/></a>
	<br/><br/>
	Крестный ход: 1-ая остановка.
	<br/><br/>
	<img alt="Путиловский собор. Крестный ход." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/7cefcf273ddfa8b27d06cf1426d80d10184292539a5f764a9e0f7473360abd36.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/a79b8818087adc8c5eef02fd820b6aefb57d811dbdc1e2d49ad67d11b2dc2cb6.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/a79b8818087adc8c5eef02fd820b6aefb57d811dbdc1e2d49ad67d11b2dc2cb6.jpg"/></a>
	<br/><br/>
	Крестный ход: прокимен перед Евангелием.
	<br/><br/>
	<img alt="Путиловский собор. Крестный ход." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c6e12b0124c68715613f69f1d2953b7b989229c59d1c01b4f82d71a6c45093e5.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/3de913ab632cbc6fc0bd35a94a165979902dab89c205417dbe080ee8437f71d4.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/3de913ab632cbc6fc0bd35a94a165979902dab89c205417dbe080ee8437f71d4.jpg"/></a>
	<br/><br/>
	Раба Божия Татиана с иконой святого великомученика Георгия Победоносца.
	<br/><br/>
	<span>Путиловский собор. Крестный ход. илья Васильевич Попов.</span><br/>
	<a><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/63f8b3cff18ddb98966ef1aa8ef757270a490d746e7acb124fd7693f32fb0475.gif"/></a>
	<br/><br/>
	Преложивший немало трудов для возрождения Путиловского собора староста храма Илья Васильевич Попов. Как видно, на крестном ходе ему пришлось тоже немало потрудиться...
	<br/><br/>
<span>Путиловский собор. Крестный ход. Илья Васильевич Попов.</span><br/>
<a><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/63f8b3cff18ddb98966ef1aa8ef757270a490d746e7acb124fd7693f32fb0475.gif"/></a>
	<br/><br/>
	... поэтому для подкрепления сил его просто необходимо было поддержать благодатью водосвятия...
	<br/><br/>
<span>Путиловский собор. Крестный ход. илья Васильевич Попов.</span><br/>
	<a><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/63f8b3cff18ddb98966ef1aa8ef757270a490d746e7acb124fd7693f32fb0475.gif"/></a>
	<br/><br/>
	... Кажется, попало в полную меру...
	<br/><br/>
	<img alt="Путиловский собор. Крестный ход." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/288561f09f4ec6278d5178cb51630506419dcb7f3838ccef98aa3b0f843f2467.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/8631aae3677e95b8109dfb63f1bb338b15e55a90bcbb029bb2fb9d3e7c33fe3e.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/8631aae3677e95b8109dfb63f1bb338b15e55a90bcbb029bb2fb9d3e7c33fe3e.jpg"/></a>
	<br/><br/>
	А это - чтоб другим не было обидно.
	<br/><br/>
	<img alt="Путиловский собор. Крестный ход." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/261f3fd1e54b710f6ad39bb01cdf1615d7aba09bfa0e793ebfeda2da1c144fdc.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/aac1e516d39022a80b14e961330607d4df6b6836f4e55bf1a99f1ac3832571fd.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/aac1e516d39022a80b14e961330607d4df6b6836f4e55bf1a99f1ac3832571fd.jpg"/></a>
	<br/><br/>
	Галина Наумовна - труженица детского центра "Гелиос" и прихожанка храма Державной иконы Божией Матери.
	<br/><br/>
	<img alt="Путиловский собор. Крестный ход." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/ad1559e786e499a481ecbd960f066f094e0554cc7a5261fc85ed8a4a3cb66aee.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/fb5428fa5848fbfa141be4c6e045358c8d4b19291c7c1dd5ee4ae0445ba81e49.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/fb5428fa5848fbfa141be4c6e045358c8d4b19291c7c1dd5ee4ae0445ba81e49.jpg"/></a>
	<br/><br/>

	<br/><br/>
	<img alt="Путиловский собор." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/d21594d33f4df62d0eea02cfd01bcd61708227e0f89043457e1e1e4c4016b98a.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/d35a00962e50d7ef7ddf951aea52205f089ac668e1cea462772ffacf2c5708f2.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/d35a00962e50d7ef7ddf951aea52205f089ac668e1cea462772ffacf2c5708f2.jpg"/></a>
	<br/><br/>
	"Помилуй нас, Боже, по велицей милости Твоей..."
	<br/><br/>
	<img alt="Путиловский собор. Христос воскресе." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/06614ed5c43e5b7e83748d595f6fde6d24b98d2db76260bf64bbaa2765cb1522.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/dd23e91d70e661a83614371788cc475ed54a4a2e9f0ebe50b5828c34b9040a11.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/dd23e91d70e661a83614371788cc475ed54a4a2e9f0ebe50b5828c34b9040a11.jpg"/></a>
	<br/><br/>
	"Христос воскресе!"
	<br/><br/>
	<img alt="Путиловский собор. Молебен." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/d0f1af4400807702537e8c70dd571ac7ce539f9487656278c041fc8523b43da2.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/3cbe1197163f75f759b3278c25932464a4e4ab24ab86767d1774c468153501c9.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/3cbe1197163f75f759b3278c25932464a4e4ab24ab86767d1774c468153501c9.jpg"/></a>
	<br/><br/>
	Целование креста после молебна.
	<br/><br/>
	<img alt="Путиловский собор. Трапеза." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/373c25a912f4566b6c5331a6fb1a9ecfed26c91eb862294b58bcd853dcd57873.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/c215fd5472262f8281c6e7f4d0aba99ff20c266ca9db445ee8c68ccfb75bbf10.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c215fd5472262f8281c6e7f4d0aba99ff20c266ca9db445ee8c68ccfb75bbf10.jpg"/></a>
	<br/><br/>
	Праздничная трапеза. В центре - отец Иоанн из Вырицы. К сожалению, после утренней службы в своем, Казанском, храме на сам молебен он не успел.
	<br/><br/>
	<img alt="Путиловский собор." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/ed8ba3b188b76902018787df7d289277cd51d55cfda7e97dc3b2bf4723bfc343.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/7e55d5d07e67b33b25fe33c3f4241744d92e39ef709596de45a76a066fa4fd14.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/7e55d5d07e67b33b25fe33c3f4241744d92e39ef709596de45a76a066fa4fd14.jpg"/></a>
	<br/><br/>
	Общая фотография (это только те, кто остался на трапезу).
	<br/><br/>

</div>

О истории Путиловского собора можно прочитать <a href="/lib/read/text-7e56eaacebb90f9e">здесь</a>.
<p>Сравнить прежний вид Путиловского собора и современный можно <a href="/archive/f12fcaa762e40983">здесь</a>.



</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/f12fcaa762e40983','news/2005/5/putilov-vie.html','4db18901f4bca24acf5bb5ae54e5c5c9fcce1cb36dfa9c75f82246c8e29b71c5','Путиловский храм.','<h5>Фотогалерея</h5>
<h2>Путиловский собор: начало XX века и начало XXI века.</h2>

<br/>

<div>
	<img alt="Путиловский собор." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/542434e36ca10e517a1944687be762692fd39cd0d9cb5414afa16688b828a4a4.jpg"/><br/>
	Вот такое когда-то было великолепие.
	<br/><br/>

	<img alt="Путиловский собор." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/518173d6ae9549d7627a89d81362c46eaaa0f8c647eb38620671e3e0b64509c6.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/3ddd7763198b5816e339f860a4fceb7499b6fa27a0a373eab785bc384fa6b910.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/3ddd7763198b5816e339f860a4fceb7499b6fa27a0a373eab785bc384fa6b910.jpg"/></a>
	<br/><br/>
	Фотография середины 20-х гг. XX века.
	<br/><br/>
	<img alt="Путиловский собор." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/011982b4b60d6489b52630801e18af2ce516da866bb50db1f770b36e0fa2a5fc.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/220154c1238c7770f75fffa96a66cc6a7a1f49c7270e105aa9ba2e98b8759cea.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/220154c1238c7770f75fffa96a66cc6a7a1f49c7270e105aa9ba2e98b8759cea.jpg"/></a>
	<br/><br/>
	А теперь собор таков,
	<br/><br/>
<img alt="Путиловский собор." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/3690e3f1a43368300dc3a4fc09c4d7b60f23ceb0a9f26d9300a925ba7e39d554.jpg"/><br/>
<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/6d71dc370652292010a4cf8dcbf1ece87f5ff74d07918fb9197c60c69198a825.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/6d71dc370652292010a4cf8dcbf1ece87f5ff74d07918fb9197c60c69198a825.jpg"/></a>
	<br/><br/>
	и таков,
	<br/><br/>
	<img alt="Путиловский собор." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/63bd3aecb53923c1aac575dd0997656ea1ac276fbae3c1a623a87daababdeff2.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/3e0fc9ec99d28c0a36a7ac576562847d22605eb87fbc2f1316cb49db0ab98516.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/3e0fc9ec99d28c0a36a7ac576562847d22605eb87fbc2f1316cb49db0ab98516.jpg"/></a>
	<br/><br/>
	и таков,
	<br/><br/>
	<img alt="Путиловский собор." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/be9a4e7156fb8dfde6a1a73ea2650d858061440b66913144bd3ede9eeebf119e.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/f29f382f39ec31995e3b62a781d9488587ea925001f6c017ae1992a46c26073a.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/f29f382f39ec31995e3b62a781d9488587ea925001f6c017ae1992a46c26073a.jpg"/></a>
	<br/><br/>
	и таков,
	<br/><br/>
	<img alt="Путиловский собор." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/1e930038b5f1465afd578e5ce385277a82ea59c81c5a054621e03adff2afd764.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/8ac3c483acf4862d132f2c547391384781ee39a8c16dc7efcc3cdf04c809323f.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/8ac3c483acf4862d132f2c547391384781ee39a8c16dc7efcc3cdf04c809323f.jpg"/></a>
	<br/><br/>
	и таков... Все, что осталось от былого величия.
	<br/><br/>
	<img alt="Путиловский собор." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/33eb351a0f8c790194e22d768cf8e9474dfe318e430543fb37b9911144809334.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/faca79d8a2fcfa46a97f158c08e1b1ec8b1002bc260ed8312eeba30380be45a1.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/faca79d8a2fcfa46a97f158c08e1b1ec8b1002bc260ed8312eeba30380be45a1.jpg"/></a>
	<br/><br/>
	Из великолепных росписей обнаружить пока удалось только одну-единственную звездочку. Дай Бог, чтобы это было только начало...
	<br/><br/>

</div>

О истории Путиловского собора можно прочитать <a href="/lib/read/text-7e56eaacebb90f9e">здесь</a>.
<p>Фотографии с 1-ой службы во вновь открытом Путиловском соборе можно посмотреть <a href="/archive/019af797d1093f99">здесь</a>.



</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/1990128930a1e8e9','news/2005/6/eglise-medicine.html','906a8cc47c20ddacc80a0b63639ad65506d24f03fd9e400ce6a5066c40ccca46','II международная духовно-медицинская конференция "Церковь и медицина" (14-16 июня 2005 г.).','<h2>II международная духовно-медицинская конференция "Церковь и медицина. Взаимодействие Русской Православной Церкви и государства в области охраны здоровья российских граждан. Вопросы православной биоэтики" (14-16 июня 2005 г.).</h2>
<br/>
<p>14-16 июня 2005 года по благословению Святейшего Патриарха Московского и всея Руси Алексия II в Свято-Троицкой Александро-Невской Лавре (Санкт-Петербургская епархия) состоялась II Международная конференция «Церковь и медицина», посвященная вопросам взаимодействия Русской Православной Церкви и государства в области охраны здоровья российских граждан, проблемам православной биоэтики.</p>
<p>Конференция была организована Санкт-Петербургской Митрополией, Отделом по церковной благотворительности и социальному служению Московского Патриархата, Санкт-Петербургским обществом православных врачей имени святителя Луки (Войно-Ясенецкого), архиепископа Симферопольского и Крымского (председатель - протоиерей Сергий Филимонов). </p>
<p>В конференции под председательством Митрополита Санкт-Петербургского и Ладожского Владимира приняли участие представители Администрации Санкт-Петербурга, Отдела по церковной благотворительности и социальному служению Московского Патриархата, Отдела по делам молодежи Русской Православной Церкви, Церковнообщественного Совета по биомедицинской этике Московской Патриархии, преподаватели Санкт-Петербургской духовной академии, председатели и члены российских обществ православных врачей Москвы, Санкт-Петербурга, Воронежа, Волгограда, Архангельска, Иваново, Коломны, Тулы, Республики Коми. Также в работе конференции приняли участие почетные гости из Греции во главе с митрополитом Иерофеем (Влахосом), Италии во главе с Элио Сгречча, профессором биоэтики и директором института биоэтики Святого Сердца в Риме, президентом Папской академии в защиту жизни, Австрии во главе с иереем Александром Лапиным, магистром богословия, доктором медицинских наук, доцентом лабораторной медицины Медицинского факультета Венского университета, а также CШA, Чехии, Украины во главе с прот. Дмитрием Гоцкалюком, представителем митрополита Крымского и Симферопольского Лазаря, Белоруссии и других стран, православные священнослужители, врачи, медицинские работники, студенты медицинских вузов, сестры милосердия и миряне из 57 городов Российской Федерации. </p>
<p><a href="http://www.mitropolia-spb.ru/rus/eventarch/2005_1/0614medical_patr.shtml">Поздравительное слово прислал Святейший Патриарх Московский и всея Руси Алексий II</a>. Прозвучали <a href="http://www.mitropolia-spb.ru/rus/eventarch/2005_1/0614medical_mv.shtml">приветствия от митрополита Санкт-Петербургского и Ладожского Владимира</a>, от председателя Синодального отдела по церковной благотворительности и социальному служению, митрополита Воронежского и Борисоглебского Сергия, от заслуженного профессора Медицинского Колледжа (г. Байлор) Х. Тристама Энгельхардта-младшего и других.

</p><p>На конференции, участие в которой приняло около 300 человек (около 200 - от Санкт-Петербургской епархии, 33 участника из Сыктывкарской епархии во главе с игуменом Филиппом Филипповым, председателем Медицинского отдела при Сыктывкарской епархии), были заслушены 32 доклада, проведены 2 круглых стола и обсуждены темы по следующим направлениям:
</p><p>- вопросы взаимодействия Церкви и государства в области охраны здоровья российских граждан в свете социальной доктрины РПЦ;</p>
<p>- вопросы биомедицинской этики в Европе и России, проблемы православной биоэтики;</p>
<p>- особенности пастырского служения в государственных и негосударственных лечебных и медико-социальных учреждениях.</p>

<p>Торжественное закрытие конференции состоялось 16 июня.

</p><p>Участники конференции приняли следующие решения:</p>
<p>1. Благодарить Высокопреосвященнейшего Митрополита Санкт-Петербургского и Ладожского Владимира за предоставленную возможность провести II Международную духовно-медицинскую конференцию «Церковь и медицина» в Богоспасаемом граде святого апостола Петра.</p>
<p>2. Отметить позитивный вклад, который вносят подобного уровня конференции, направленные на сближение позиций Церкви и медицины.</p>
<p>3. Признать целесообразным регулярное проведение конференций и съездов, посвященных церковно-государственным отношениям в сфере здравоохранения, социальной защиты населения и молодежной политики, вопросам взаимодействия Церкви и медицины.</p>
<p>4. Признать необходимым осуществлять взаимодействие Церкви и государства в области охраны здоровья на основе подписанного 15 апреля 2005 года Патриархом Московским и всея Руси Алексием и Министром здравоохранения и социального развития РФ М.Ю. Зурабовым Соглашения о взаимном сотрудничестве.</p>
<p>5. Просить Церковно-общественный совет по биомедицинской этике при Московской Патриархии подготовить текст обращения в Государственную Думу и Совет Федерации Федерального собрания РФ с предложением законодательно обеспечить: </p>
<p>- правовую защиту человеческой жизни с момента зачатия; </p>
<p>- право медицинских работников на отказ от медицинских действий, противоречащих их нравственным или религиозным убеждениям, в том числе, от производства аборта; </p>
<p>- принятие правовой нормы, согласно которой врач не должен настаивать на аборте, стерилизации, контрацепции по немедицинским показаниям; </p>
<p>- продление моратория на клонирование человека.</p>
<p>6. Обратиться к Священноначалию Русской Православной Церкви с просьбой благословить участие представителей Церковно-общественного совета по биомедицинской этики Московской Патриархии в работе Российской национальной биомедицинской ассоциации.</p>
<p>7. Одобрить Заявление Церковно-общественного Совета по биомедицинской этике при Московской Патриархии от 04.06.2005 «О недопустимости использования в медицине эмбриональных стволовых клеток человека».</p>
<p>8. Обратиться к Священноначалию Русской Православной Церкви с просьбой рассмотреть вопрос о дополнении текста Основ социальной концепции Русской Православной Церкви соответствующим разделом на основе упомянутого в п. 7 Заявления.</p>
<p>9. Создать рабочую группу по подготовке положения о Международной ассоциации православных врачей и соответствующих уставных документов для их представления Святейшему Патриарху Московскому и всея Руси.</p>
<p>10. Образовать рабочую группу для подготовки положения о статусе сестры милосердия в Русской Православной Церкви.</p>
<p>11. Считать полезным использование позитивного опыта Поместных Православных Церквей и Римско-Католической Церкви в области охраны здоровья граждан и биомедицинской этики.</p>
<p>12. Признать плодотворными труды клириков и мирян Русской Православной Церкви по преодолению пьянства и наркомании. Считать целесообразным распространение традиционного опыта, накопленного церковно-общественным трезвенническим движением.</p>

<br/>
Фотографии с конференции можно посмотреть <a href="/gallery/album-d766677ead240498">здесь</a>.<p></p>
<br/>
<p><i>По материалам <a href="http://www.mitropolia-spb.ru/">сайта СПб митрополии</a>.</i>



</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/f7fa7c66525eab06','news/2005/6/posolodino.html','0d3edebc00f5aecd163aa22fc3a74228be4804b720230039bbc9570f6a4383e5','Поездка в Посолодино (3 июня 2005 г.).','<h3>Наши паломничества</h3>
<h2>Поездка в Посолодино (3 июня 2005 г.).</h2>
<br/>
<p> Эта поездка планировалась давно, еще в феврале. Но было решено не спешить перед постом и не ездить в сам Великий Пост, а поехать после Пасхи — время более благоприятное для паломничества.
</p><p>Поездка была связана с именем недавно прославленного новомученика — <a href="/lib/read/text-1528c51575b7bc9e">священномученика Николая (Кулигина)</a>, который родилс в Посолодино и служил там, много потрудившись над созданием посолодинского храма, точнее — с первой написанной ему иконой, которую было решено освятить в храме, поднятым трудами священномученика Николая и его отца — протоиерея Петра Кулигина.
</p><p> Последним местом служения священномученика Николая был Покровский храм в селе Рыбацкое (он и был убит в день Покрова Пресвятой Богородицы). Но этот храм в советское время был полностью разрушен. Сейчас воссоздана община этого храма, которая ведет работу по созданию новой церкви на месте разрушенной старой.
</p><p> Паломничество началось рано утром, а закончилось поздно вечером. Кроме Посолодино наша паломническая группа посетила церковь в Мариенбурге, где находится <a href="/lib/read/text-c481a102fafff7bf">мироточивая икона Божией Матери «Взыскание погибших»</a>, храмы г. Луга, поклонилась мощам <a href="/lib/read/text-e1d0ec4fd0961e36">преподобномученика Трифона Городецкого</a> в восстанавлеваемом Городецком монастыре, а также побывала на месте, где располагался женский Нежадовский монастырь, который — Бог даст — со временем будет восстановлен.
</p><p> Фотографии с этого паломничества можно посмотреть <a href="/gallery/album-cbe71df477ed60bc">здесь</a>.
</p><p> Житие священномученика Николая Кулигина находится <a href="/lib/read/text-1528c51575b7bc9e">здесь</a>.
</p><p> Житие преподобномученика <a href="/lib/read/text-e1d0ec4fd0961e36">Трифона Городецкого находится здесь</a>.
</p><p> О Мироточивой иконе Божией Матери <a href="/lib/read/text-c481a102fafff7bf">"Взыскание погибших" можно почитать здесь</a>.



</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/e8ffcd160b95d9aa','news/2005/8/foto-pes.html','a5d8da0d14cb804278b0962232eb3861a6557bb85e477b62636e2fa938593de5','Храм преподобного Серафима Саровского в Песочном.','<h5>ФОТОГАЛЕРЕЯ</h5>
<h3>Наши визиты</h3>
<h2>Престольный праздник храма преподобного Серафима Саровского в поселке Песочное (1 августа 2005 г.).</h2>
<br/>
Об истории храма прп. Серафима Саровского в поселке Песочное (ранее - Графская) можно почитать <a href="/lib/read/text-511c6947dc6950d6">здесь</a>.
<br/>
<div>

	<img alt="Престольный праздник храма преподобного Серафима Саровского в Песочном. Настоятель храма отец Игорь Филин." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/712af8c8102dcafaae4307fc288958d1e50720f893a529577dc386c02d915791.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/00af71b66a92e71788553304877d09272cb249af6e05b09261452bdbdcd045f6.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/00af71b66a92e71788553304877d09272cb249af6e05b09261452bdbdcd045f6.jpg"/></a>
	Настоятель храма в Песочном протоиерей Игорь Филин.
<br/><br/>

	<img alt="Престольный праздник храма преподобного Серафима Саровского в Песочном. Часовня на источнике. Архимандрит Викентий." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/3754f9eda23389358540a0e63cf6dac5e6f6e84f8210740e7b11d2882334b8d1.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/73d10b5e59d5ec78fc60c6af79c64a0b2868e78680d747bf838d8666944c1431.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/73d10b5e59d5ec78fc60c6af79c64a0b2868e78680d747bf838d8666944c1431.jpg"/></a>
	Часовня прп. Серафима Саровского на источнике и настоятель храма Казанской иконы Божией Матери в Зеленогорске архимандрит Викентий (Кузьмин).
<br/><br/>

	<img alt="Престольный праздник храма преподобного Серафима Саровского в Песочном. Хор храма Владимирской иконы Божией Матери. Регент - Ирина Богдашова." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/b88a2bb447b70be4b820b546796c047cb9713418c909f2cb37555eb0e0ec9191.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/a80fa7a0fdb544956fd2e85c2dd04f2881d1af32fe381c60fa85fe6d5101e40c.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/a80fa7a0fdb544956fd2e85c2dd04f2881d1af32fe381c60fa85fe6d5101e40c.jpg"/></a>
	Освящение воды на Серафимовском источнике. Поет детский хор храма Владимирской иконы Божией Матери. Регент - Ирина Богдашова.
<br/><br/>

	<img alt="Престольный праздник храма преподобного Серафима Саровского в Песочном. Сестры обители веры и милосердия." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/ad8cae586fd87b785f45cfa22e6c3418076f2ad41afb0ca3eff7a2041758df54.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/1dd2b6554bf98724fa466e336a85ceb8bc3d4526c8ddb13f8dd59888f1db9d2f.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/1dd2b6554bf98724fa466e336a85ceb8bc3d4526c8ddb13f8dd59888f1db9d2f.jpg"/></a>
	Водосвятный молебен. Сестры "Обители веры и милосердия".
<br/><br/>

	<img alt="Престольный праздник храма преподобного Серафима Саровского в Песочном. Освящение воды." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/d3d3a5ade5e2ef907f28b3aa2d971f53ae47f903b1bd1fb416afbf3d6b36bd20.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/00af71b66a92e71788553304877d09272cb249af6e05b09261452bdbdcd045f6.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/00af71b66a92e71788553304877d09272cb249af6e05b09261452bdbdcd045f6.jpg"/></a>
	Водосвятный молебен. В центре - прихожанка нашего храма раба Божия Маргарита.
<br/><br/>

	<img alt="Престольный праздник храма преподобного Серафима Саровского в Песочном. Водосвятный молебен. Прот. Игорь Филин." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/ec3b2ac00108f2612509d16ca529eb88583a5589c4f1f8fe24639b411928c220.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/00af71b66a92e71788553304877d09272cb249af6e05b09261452bdbdcd045f6.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/00af71b66a92e71788553304877d09272cb249af6e05b09261452bdbdcd045f6.jpg"/></a>
	Водосвятный молебен. Воду освящает настоятель о. Игорь Филин.
<br/><br/>

	<img alt="Престольный праздник храма преподобного Серафима Саровского в Песочном. Освящение воды. Отец Игорь Филин." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c3049029b526ad5516c505a8280ca27111894e2642cc5297da912c950817fce5.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/c2243ef1b1e3c07690e26dabf056e33ba8dd2f7d937d03e474b3a2a6f3cbc5d1.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c2243ef1b1e3c07690e26dabf056e33ba8dd2f7d937d03e474b3a2a6f3cbc5d1.jpg"/></a>
	Водсвятный молебен. Кропление собравшихся святой водой, взятой из источника.
<br/><br/>

	<img alt="Престольный праздник храма преподобного Серафима Саровского в Песочном. Крестный ход." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/6bade022016b3294745a804c5f5b6593166681cc57c8a5a5d953fddf9deb029a.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/2b3672b1d3c82e6a7c2d573e73b8192db2f6acda75e3668cbdf5d7dd9a4823c6.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/2b3672b1d3c82e6a7c2d573e73b8192db2f6acda75e3668cbdf5d7dd9a4823c6.jpg"/></a>
	Крестный ход. Возвращение в храм с источника.
<br/><br/>

	<img alt="Престольный праздник храма преподобного Серафима Саровского в Песочном. Крестный ход." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/00ddad9e3946e091757a2272d835a18661147a59d8d0fe01cd186585733c504e.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/1c9f6ff4730cb515f600978edc0bb5999045e15a023793987b60822f4043c8c3.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/1c9f6ff4730cb515f600978edc0bb5999045e15a023793987b60822f4043c8c3.jpg"/></a>
	Крестный ход. Вид на храм преподобного Серафима Саровского.
<br/><br/>

	<img alt="Престольный праздник храма преподобного Серафима Саровского в Песочном. Крестный ход." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/b1f3b3d8069fb5c88d36b28fa8dfb6fd00c91bf41a760ba9141d8da8bfabd830.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/fd6be2724980bd410a202eb8cd92444d7aecebd8c96cfa0a0d0ee2f1d85c2bbf.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/fd6be2724980bd410a202eb8cd92444d7aecebd8c96cfa0a0d0ee2f1d85c2bbf.jpg"/></a>
	Крестный ход. Вот сколько было крестоходцев.
<br/><br/>

	<img alt="Престольный праздник храма преподобного Серафима Саровского в Песочном." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/cba8c717d22096e4410a8b1a41282e98234e21052919f8f20e3bce4a07d2ac25.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/97399b3c8fd4448d5d7e2de2a2481b4f641077d1d3caa7f4aeaac07519b63b62.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/97399b3c8fd4448d5d7e2de2a2481b4f641077d1d3caa7f4aeaac07519b63b62.jpg"/></a>
	Храм преподобного Серафима Саровского. Внутренний вид.
<br/><br/>

	<img alt="Престольный праздник храма преподобного Серафима Саровского в Песочном. Трапеза." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/70212ae8011fd611743cfbefa7c4a9596fac3bf7f714429a4be07839439e20fa.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/0b73008b93b6c6d392b5fb5ab25d3719e19833f6f79e633c4c33d34f4c5d68ed.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/0b73008b93b6c6d392b5fb5ab25d3719e19833f6f79e633c4c33d34f4c5d68ed.jpg"/></a>
	Для богомольцев в церковном дворе был накрыт стол с угощениями.
<br/><br/>

	<img alt="Престольный праздник храма преподобного Серафима Саровского в Песочном. Трапеза." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/d3afa176e2acfae496becf5ce8ae2c4723f9db0ab63b8767b9eaacfebe1b1f93.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/d0e42ebe9058270aeb572f079374984cdf5b3492543105c97c1dbda5c485e055.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/d0e42ebe9058270aeb572f079374984cdf5b3492543105c97c1dbda5c485e055.jpg"/></a>
	Богомольцы не заставили себя ждать (еще бы - все моление закончилось в 3-м часу по полудни).
<br/><br/>

	<img alt="Престольный праздник храма преподобного Серафима Саровского в Песочном. Камень Графское." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/717a9df694421c1ea650c0c7def19161e618bad98ab784a320caf18d11a4ff25.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/10cc642878af2ad468a2252649849997af597fb17de1ede733cabbd9f80036ea.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/10cc642878af2ad468a2252649849997af597fb17de1ede733cabbd9f80036ea.jpg"/></a>
	Камень времен начала восстановления храма с надписью прежнего названия этого места - Графское.
<br/><br/>

</div>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/aeb7febc897d8538','news/2006/04/foto-brazhnikov06.html','c5a3828ff884fe5326122f8194ceaa33847f415a64d60595ab960533770f7bdd','Бражниковские чтения ( 3—8 апреля 2006 г.).','<h5>ФОТОГАЛЕРЕЯ</h5>
<br/>
<h2>Бражниковские чтения. Концерт «Православные певческие традиции» (3 апреля 2006 г.).</h2>
<br/>
В рамках ежегодных Бражниковских чтений, которые в 2006 г. проходили с 3 по 8 апреля, в концертном зале Консерватории (Театральная пл., 3) прошел концерт «Православные певческие традиции» (3 апреля).<p>
В концерте приняли участия следующие коллективы:</p><p>
— хор Санкт-Петербургского подворья Оптиной пустыни,</p><p>
— ансамбль древнерусской музыки «Знамение» п/у Татьяны Швец,</p><p>
— ансамбль древнерусского певческого искусства «Ключ разумения» п/у Натальи Мосягиной,</p><p>
— шрузинский хор храма Шестаковской иконы Божией Матери.</p><p>
— фольклорный ансамбль Консерватории п/у Анатолия Мехнецова,</p><p>
В программе прозвучали знаменный, сербский, болгарский роспевы, троестрочное пение, грузинские духовные песнопения, традиция казаков-некрасовцев.</p><p>
Ниже представлены несколько фотографий с этого концерта.

</p><div>
<img alt="Бражниковские чтения. Концерт." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/5253b944c65e37d133a3e551cd34569cf5111c2535a347e0162b39895e742c71.jpg"/><br/>
Бражниковские чтения. Выступление ансамбля древнерусской музыки «Знамение».
<br/><br/>

<img alt="Бражниковские чтения. Концерт." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/89ea95f8dcd1fd592027ab724a4560bec942c5caf5336577977cc5a5a8c3e78a.jpg"/><br/>
Бражниковские чтения. Совместное выступление ансамбля древнерусского певческого искусства «Ключ разумения» и грузинского хора храма Шестаковской иконы Божией Матери.
<br/><br/>

<img alt="Бражниковские чтения. Концерт." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/2d5566af791ee8fb6901e381d68c31a49b5d9e2dfd095bca0fbf306e26c42975.jpg"/><br/>
Бражниковские чтения. Выступление фольклорного ансамбля Санкт-Петербургской консерватории.
<br/><br/>

</div>
<br/><br/>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/84c60e658de291b4','news/2006/05/foto-icon-sobor.html','f82b2a3b0b3ad3d2b971a3fd43e7f7f26a9a6836e8f4b174f60922203e8e7f4a','Память Святых Отцов I Вселенского Собора.','<h5>ФОТОГАЛЕРЕЯ</h5>
<h3>Наши праздники</h3>
<h2>Освящение иконы Святых Отцов I Вселенского Собора (3 июня 2006 г.).</h2>
К дню памяти Святых Отцов I Вселенского Собора для нашего храма была написана икона, которую освятили перед праздничным Всенощным бдением.
<br/><br/>

<div>
	<img alt="Икона Отцов I Вселенского Собора." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/b773175b211c8aac6a650056c5b69d509ed9b70052294463d8092646e171a425.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/4b09dbacb87d131d6c878379d2d6973e144ba798690927006a9772911d5b7b8a.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/4b09dbacb87d131d6c878379d2d6973e144ba798690927006a9772911d5b7b8a.jpg"/></a>
	Икона Отцов I Вселенского Собора храма Державной иконы Божией Матери.
	<br/><br/>

	<img alt="Икона Отцов 1-го Вселенского Собора." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/fa5ec6a44d6163d23c08d7f23c30e0fb5535bfe0aa92abec0deb9a402b1abe05.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/227ffb40723091b28dcce34db78d2eafbfa14679a18395007bc75d6ade5ee8ee.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/227ffb40723091b28dcce34db78d2eafbfa14679a18395007bc75d6ade5ee8ee.jpg"/></a>
	Икона Отцов I Вселенского Собора. Чин освящения.
	<br/><br/>

</div>


<br/>
<br/>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/168c658792b48b10','news/2006/08/foto-makar.html','ab5c09d5999b5361cb015b738af6f8820a0a54eebf1a65abd202ec24cb3fb322','Макариева пустынь.','<h5>ФОТОГАЛЕРЕЯ</h5>
<h2>Паломничество в Макариеву пустынь (27 августа 2006 г.).</h2>
<br/><br/>
Макариева пустынь основана преподобным Макарием в XVI в. В 1932 г. она была закрыта, а монахи расстреляны. В 90-х гг. началось возрождение Макариевой пустыни. Сейчас она является скитом Тихвинского мужского монастыря.
<p>Макариева пустынь находится между дер. Шапки и г. Любань. С основной дороги надо еще проехать (скорее пройти, потому что дорога очень плохая и для того, чтобы проехать, нужна немалая решимость) километров 7 (нам удалось проехать 5 км). вот как выглядит Макариева пустынь на сегодняшний день.

</p><div>
	<img alt="Макариева пустынь." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/a1b2bd8ca8948bd8c0cf792b341e234c0c78ed730da27cb0a8957023c6fc5eb6.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/4e08866ee91571807edea1b63ab8718b93bff633deeea9c968631612bfd0aff6.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/4e08866ee91571807edea1b63ab8718b93bff633deeea9c968631612bfd0aff6.jpg"/></a>
	Макариева пустынь. Крест, установленный в память о павших здесь воинах.
	<br/><br/>

	<img alt="Макариева пустынь." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/dd86315d1c48a2b9dd4509ff5e0fce63105eef838cbc13b70e14f6d213011f25.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/85054adbb5996b59bb3761d9b0d3143cdef77bc8d4abfad5ab8062786566bdb4.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/85054adbb5996b59bb3761d9b0d3143cdef77bc8d4abfad5ab8062786566bdb4.jpg"/></a>
	Макариева пустынь. Под крестом - найденные каски русских солдат.
	<br/><br/>

	<img alt="Макариева пустынь." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/b4ad36a6c5fdb4d810dc61c4b2342e647c228be36cad93ae5a34229f33f1796a.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/501dadc79f9659e87094691d8de5f3b8b1c48dc24ae70e616c681ccd9da33272.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/501dadc79f9659e87094691d8de5f3b8b1c48dc24ae70e616c681ccd9da33272.jpg"/></a>
	Макариева пустынь. А это - немецкая каска.
	<br/><br/>

	<img alt="Макариева пустынь." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/8493c28e264c46aa8a9a0ae90e3e5ef27bb43a49b60dfa40e9b098481545e1f5.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/25ed7c0023efbc6da511abbb397e05d085654b8e0047a08cfd9f2ac6439163cb.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/25ed7c0023efbc6da511abbb397e05d085654b8e0047a08cfd9f2ac6439163cb.jpg"/></a>
	Макариева пустынь. Идет строительсво нового храма (старый, он был левее, недавно сгорел дотла).
	<br/><br/>

	<img alt="Макариева пустынь." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/2efe2cfcaae0928a7d49e21041f902c5aaf2d9469be7d978ef107b0e0d587521.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/37c6b9854b9a2951015f6215e963c4dcc500430beed46d19fff4fdeb302b4e77.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/37c6b9854b9a2951015f6215e963c4dcc500430beed46d19fff4fdeb302b4e77.jpg"/></a>
	Макариева пустынь. Лапти, найденные при строительстве храма. Утверждают, что им 350 лет (хотите верьте, хотите - нет).
	<br/><br/>


<p><a href="/gallery">На главную страницу Фотогалереи.</a>


<br/>
<br/>


</p></div>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/9acf8817228b234b','news/2006/10/foto-vyrica020906.html','c72ddb968dc3ef588f4a7673c14c4804e20639e45fdb576ebcc96a20fc301690','Вырица (2 сентября 2006 г.).','<h5>ФОТОГАЛЕРЕЯ</h5>
<h2>Наши паломничества</h2><h2>
</h2><h2>Паломничество в Вырицу в храмы Казанской иконы Божией Матери, апп. Петра и Павла и св. прав. Иоанна Кронштадтского (2 сентября 2006 г.).</h2>
<br/>
<p>В 6-й раз паломники нашего храма в Вырице, но впервые кроме храма Казанской иконы Божией Матери и часовни, где покоятся под спудом мощи св. прп. Серафима Вырицкого, мы заехали и в другой храмовый комплекс - церковь свв. апп. Петра и Павла и недавно построенную церковь св. прав. Иоанна Кронштадтского.
</p><p>Фотографии с предыдущих поездок можно посмотреть <a href="/gallery/album-d4ad8a86328e13d6">здесь</a>, <a href="/gallery/album-6a094f4888dc99ef">здесь</a>, <a href="/gallery/album-77ff0adb12bbf2ae">здесь</a> и <a href="/gallery/album-f7eb44edf72f8fb0">здесь</a>.
</p><p>А ниже - фотографии с этой поездки, 2-й нашей поездки в Вырицу в этом году.
<br/>

</p><div>
	<img alt="Вырица. Паломничество. Храм св. Иоанна Кронштадтского." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/b73ed6485cb906eb120a63218517b72e140cc93c5dcbbc81c43cf20d58581532.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/6801f979f14f5db9f81955076d10664551e3056ba06fae3268d815443cf0af40.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/6801f979f14f5db9f81955076d10664551e3056ba06fae3268d815443cf0af40.jpg"/></a>
	Вырица. Храм св. Иоанна Кронштадтского. Построен совсем недавно. Здесь сейчас и проходят службы и находится ковчежец с частицами мощей многих святых (в т.ч. апп. Петра и Павла, свщмч. Игнатия Богоносца, свт. Николая Чудотворца, вмч. Георгия Победоносца, свт. Иоанна Златоустого, вмц. Анастасии Узорешительницы),
	<br/><br/>

	<img alt="Вырица. Паломничество. Храм св. апп. Петра и Павла." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/77ef72ca0333c7146c65cd51942927abaf8440ef4fb431c8addad71229dc5213.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/c32b2c0ab5fa360d95e7824bf99a6aae20589ced5d8a36c96df91d839fc91d55.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c32b2c0ab5fa360d95e7824bf99a6aae20589ced5d8a36c96df91d839fc91d55.jpg"/></a>
	а храм свв. апп. Петра и Павла закрыт на капитальный ремонт. Несмотря на то, что храму всего лишь 98 лет, он сильно пострадал в годы советских гонений и во время Великой Отечественной войны.
	<br/><br/>

	<img alt="Вырица. Паломничество. " loading="lazy" src="https://media.derzhavnaya.spb.ru/library/461d4e18640e28b7d8ca9c1bc42bc4b3b4fb2d37d0433aa1c69e0026a9451a44.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/fd69300cfcd98fa0558dcfc63c8c3aced0d8fd79c69b7d83af5cb7b0dce3b8c5.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/fd69300cfcd98fa0558dcfc63c8c3aced0d8fd79c69b7d83af5cb7b0dce3b8c5.jpg"/></a>
	Вырица. А это мы у моглики внучки св. прп. Серафима Вырицкого, находящейся с восточной стороны часовни, в которой могилки ее духоносных предков.
	<br/><br/>

	<img alt="Вырица. Паломничество. Схимонахиня Варвара." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/f6eb47c79b469a515734826aca990ac25912f13d00505e09c252a0695c6adf9a.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/81c8c1376f82138d4c6928d85b3e5fdd779db959c1c1a6179e3dbfa8a92d8726.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/81c8c1376f82138d4c6928d85b3e5fdd779db959c1c1a6179e3dbfa8a92d8726.jpg"/></a>
	Заупокойная лития на могиле еще одного вырицкого светильника - схимонахини Варвары, "послушницы Божией Матери".
	<br/><br/>

</div>


<br/>
<br/>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/4dd23558bbde492b','news/2006/2/bogolubova.html','561ee2362d03207a84d99826f0a433dafa2003830cbcd23cd3924e7af7c14f89','Доклад президента славянского фонда России, заслуженного работника культуры РФ, члена Общественной Палаты РФ Г.В. Боголюбовой "Славянская культура в эпоху глобализации".','<h2>XIV Рождественские чтения в Москве (2006 г.).</h2>
<h2>Доклад президента славянского фонда России, заслуженного работника культуры РФ, члена Общественной Палаты РФ Г.В. Боголюбовой "Славянская культура в эпоху глобализации".</h2>
<br/>
<p>В истории славянских народов Константинополь сыграл огромную роль. Он был крупнейшим центром европейской культуры в течение более тысячи лет: от античной эпохи до развитого средневековья, практически до эпохи ренессанса, в которую он внес большой вклад. Отсюда, из Византии, к славянским народам пришла письменность. Отсюда же пришло ко многим из них и христианство, принявшее позднее черты православия. Падение Константинополя в 1453 году угасило этот очаг культуры. Для славянских народов это был сильный удар со многими негативными последствиями. Больше других пострадали южнославянские народы — болгары и сербы, а также греки и румыны, попавшие на долгие века под османское владычество.</p>
<p>Но бурный расцвет славянских культур в XVIII и XIX  веках, способствовал становлению национального самосознания, именно культура, борьба за её национальные формы явилась основной сферой политической, общественной и духовной жизни славянства. Происходит становление новых литературных языков, собиратели фольклора дают импульс к созданию оригинальных произведений народного творчества. Славянский романтизм       становится ведущим стилем эпох, основная направленность которого, основывается на идеях патриотизма. Появились выдающиеся поэты, художники, композиторы: Пушкин, Лермонтов, Чайковский, Мусоргский, Суриков, Верещагин - целая плеяда деятелей культуры, внёсших огромный вклад в европейское культурное пространство.</p>
<p>Были сломлены представления сложившиеся в западных странах о том, что европейская цивилизация сконцентрирована лишь вокруг романо-германской оси. Между тем европейский континент даже с этнополитической точки зрения — всегда был славяно-романо-германским треугольником. А культура играла и играет основополагающую роль в понятии цивилизации.</p>
<p>Европейская цивилизация представляется весьма сложным явлением. В основе ее лежат христианство (будь то в католической, православной или протестантской форме) и античное наследие (эллинское и римское). Она вышла далеко за пределы европейского континента и включает в себя Северную Америку (США и Канаду), Латинскую Америку, Австралию и даже Новую Зеландию. Очевидно, что отдельные ее части обладают определенным своеобразием и известной автономией. Такой автономией обладает и «славянский мир», т.е. совокупность славянских народов, по крайней мере, та их часть, которая пред­ставлена православными народами. С известной долей условности сюда примыкают и народы, входящие в круг «поствизантийского наследия» (в Европе — греки и румыны, на Кавказе — грузины и армяне). Говоря о славянах, следует учитывать, что они никогда не жили изолированно от других народов, тесно с ними взаимодействовали, а в отношениях между собой - нередко враждовали.</p>
<p>Если взять европейскую цивилизацию в рамках европейского континента, то надо отметить, что она представлена рядом базовых культур, в число которых входят французская, германская, английская, итальянская, а также русская культура. Для русской культуры и ее гуманитарного комплекса характерно наличие трёх проблем, которые появились в период формирования современного национального самосознания в XIX веке и памятны по дискуссиям того времени между славянофилами и западниками - «Россия и славянский мир» и «Россия и Запад», «Россия и Восток». Все эти три проблемы составляют тот далеко не равнобедренный треугольник, в котором бьется живая мысль и в настоящее время. </p>
<p>Отмеченные проблемы всегда волновали русское общественное мнение. Естественно, что интерес к ним возрастал в переломные эпохи. В самом   начале Первой мировой войны Валерий Брюсов — поэт-философ, энциклопедически образованный человек, обладавший широчайшими знаниями и умением формулировать проблемы, написал стихотворение, в котором было следующее четверостишие:</p>
<p>Не надо несбыточных грез. Не надо красивых утопий. Мы старый решаем вопрос:</p>
<p>Кто мы в этой старой Европе?</p>
<p>Хотя В. Брюсов и не дал окончательного ответа на этот вопрос, характерно, что он как бы перекликался с известным стихотворением Александра Блока: «Да, скифы мы, да азиаты мы, с раскосыми и жадными очами». Так ли это? Теория «Евразийства» стала заполнять культурное пространство России. Её объявляют особой цивилизацией с евразийским менталитетом. Выдающийся русский учёный Н.А.Бердяев считал эту теорию вредной, так как она отрезала Россию от славянства, отмежёвывала от Европы и отодвигала далеко на Восток. Россия всегда была страной, органически входящей в европейскую цивилизацию, и с соответствующей культурой, которая имеет, конечно, ярко выраженное своеобразие. Выдающийся современный славяновед, профессор, директор института славяноведения В.К.Волков, так ответил на поставленный В.Брюсовым вопрос:</p>
<p>О нет, не скифы мы, не гунны, не сарматы</p>
<p>Мы европейцы, а не азиаты.</p>
<p>Если говорить о нынешнем положении славянских народов в рамках европейской цивилизации, придется констатировать их крайнюю распыленность. Крушение коммунистического строя сопровождалось распадом многонациональных государств — СССР, Югославии, Чехословакии, проживших более 70 лет в рамках единых государств. Причины такого разъединения коренятся в особенностях доставшихся в наследие от советского периода как следствие не только социальных, но и национальных экспериментов, проводившихся над целыми народами. Это третий переживаемый славянскими народами кризис в отношениях между собой (первые два наблюдались после Берлинского конгресса 1878 г. и после Октябрьской революции в России 1917г., когда правительство демонстративно отмежевывалось от любых форм сотрудничества славянских народов). Вновь образованные славянские государства на постсоветском и постюгославском пространстве редко ладят между собой, многие из них стремятся к вступлению в НАТО и в Европейский Союз, причем пренебрегая прежним сотрудничеством.</p>
<p>Между тем эпоха глобализации и информатики, в которую мы ныне вступили, несет с собой не только заложенные в ней положительные технические возможности, но и определенные угрозы национальным культурам. Засилье безликой, массовой поп-культуры, базирующейся на формуле трёх «С» страхе - сексе - силе, не только на экранах телевизоров, но и в повседневном быту, грозит cвести национальную идентичность до этнографического уровня. Особенно тяжелые испытания судьба может приготовить малым славянским народам, недавно обретшим свою государственность, каких теперь немало. Словенцев и македонцев насчитывается до 2 млн. человек. Словаков и хорватов — до 5 млн. Каков должен быть порог численности народов, способных выстоять в глобализирующемся мире?</p>
<p>Совершенно естественно, что каждая славянская страна в своих действиях будет руководствоваться собственными национально-государственными интересами. Никто не прогно­зирует каких-то политических объединений по этническому признаку. Но сотрудничество стран, экономика которых складывалась ранее в рамках единого народно-хозяйственного комплекса, просто необходимо. К числу приоритетных сфер сотрудничества относится и культура. При этом нельзя допускать проявления ксенофобии, которая грозит серьезными политическими конфликтами. Она существует между отдельными славянскими народами.</p>
<p>Но наиболее тяжкие последствия может повлечь за собой русофобия, которая в последнее десятилетие дала о себе знать как в прибалтийских странах, так и в некоторых славянских государствах. Эти настроения опасны, в первую очередь, для них самих. Русофобия — это раковая опухоль на теле славянства. Для оценки ее следует иметь в виду, что Россия является крупнейшим славянским государством, а русские по численности составляют большую половину всех славян. Более того, русская культура обладает статусом одной из базовых культур европейской цивилизации, чем не может похвастаться ни один другой славянский народ. Даже с этой точки зрения русофобия сродни желанию плюнуть в колодец, из которого потом придется напиться. Следует также иметь в виду, что «новый мировой порядок», становление которого мы наблюдаем сейчас и который является очередной конкретно-исторической системой международных отношений, не может быть вечным.</p>
<p>Но и в нынешней геополитической ситуации, если отбросить пропагандистскую шелуху и не быть жертвой информационно-психологической войны, которая не прекращается в мире ни на минуту, Россия ни в коей мере не является пешкой, она остается     великой     державой      по      своему политическому весу и военной мощи. Что же касается ее экономического положения (которое также улучшается), то еще наш великий историк В.О. Ключевский отмечал, что уровень жизни россиян никогда не соответствовал ее реальной роли в мировой политике.</p>
<p>Подводя итог сказанному, хочу еще раз подчеркнуть: славянство в целом и Россия, в частности, принадлежат по всем параметрам европейской цивилизации. Вклад всех народов и их культур в ее развитие чрезвычайно высок. И нам надо постараться сохранить все то ценное, что было накоплено веками. Культура есть материализованная субстанция духовного состояния общества. И оттого, каким будет духовное состояние общества, зависит будущее нашей страны, будущее цивилизации, будущее нашей планеты Земля!</p><p>(В докладе использованы материалы международного симпозиума «Славянский мир в третьем тысячелетии», научные исследования Члена-корреспондента РАН, директора института славяноведения РАН - В.К.Волкова).</p><div><a href="http://prokimen.ru/"><em>Отдел религиозного образования и катехизации РПЦ</em></a></div><br/>


<br/>
Фотографии с секции "Глобализация: векторы разрушения и пути защиты" можно посмотреть <a href="/gallery/album-7f426f29cefeaac2">здесь</a>.
<br/>
Резолюцию секции "Глобализация: векторы разрушения и пути защиты" можно почитать <a href="/archive/94fd5a9971e1542b">здесь</a>.
<br/>
Другие документы с XIV Рождественских чтений можно почитать <a href="/archive/1ea3165b88516935">здесь</a>.


<br/>
<br/>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/71f111e517cd0cb9','news/2006/2/gavroch.html','4d286817ac5ec4d64a76d2ccf00574583d3deb510b73755e73d8da45aebd19f5','Конференция «В России все дети – наши. Проблемы беспризорности».','<h2>XIV Рождественские чтения в Москве (2006 г.).</h2>
<h2>Конференция «В России все дети – наши. Проблемы беспризорности».</h2>
<br/>
Эта секция проходила в два дня - 1 и 2 февраля - в конференц-зале Российского государственного социального университета (РГСУ). Председателем ее был епископ Сыктывкарский и Воркутинский Питирим, сопредседателями -  игумен Феофилакт (Безукладников), благочинный храмов Всехсвятского округа г. Москвы, и диакон Валерий Бахтеров, клирик Патриаршего подворья Высоко-Петровского монастыря, референт сектора церковно-приходского образования Отдела религиозного образования и катехизации РПЦ, директор православной школы во имя свт. Филарета Московского в Зеленограде.<p>
</p><p>1 февраля были подняты вопросы нравственного и религиозного воспитания детей-сирот. Особое внимание было уделено проблеме определения воспитанников детских домов в семьях.</p>
<p>«Каким бы ни был интернат, он никогда не заменит ребёнку семью», - подчеркнул в своём выступлении преосвященный Питирим, епископ Сыктывкарский и Воркутинский. Владыка рассказал о детском Воркутинском летнем лагере для сирот, который сейчас вмешает 350 человек и на 50% финансируется государством. </p>
<p>Епископ Питирим считает, что «усыновление - это борьба с беспризорностью. Почти 100% детей хотят жить в семьях. «Мы не можем решить проблему беспризорности с помощью детских домов. Дети не хотят возвращаться в интернаты. Пока этот вопрос не будет рассматриваться на государственном уровне, все наши старания будут сводиться к нулю», - сказал владыка. </p>
<p>Также с докладом «Актуальные проблемы социальной профилактики детской безнадзорности» выступила начальник отдела социальной поддержки детей с ограниченными возможностями, профилактики трудной жизненной ситуации детей Министерства здравоохранения и социального развития РФ Нина Александровна Шахина, которая отметила, что «социальным службам не хватает финансовой поддержки и кадров. Но, несмотря на это, по государственной статистике, в 2002 году беспризорников было 9,6 тысяч, а к 2004 году - 5,7 тысяч детей».                          </p>
<p>«Мы должны сознавать, что без Церкви проблему беспризорности не решить. Сегодня по благословлению Патриарха при монастырях и храмах открываются приюты, где дети определяют свой дальнейший путь во взрослой жизни благодаря молитве и труду. Они приумножают любовь,  исходящую от их наставников и передают её окружающим», - считает настоятельница Свято–Николаевского Черноостровского монастыря из города Малоярославец игуменья Николая (Ильина), которая сделала доклад на тему «Православное воспитание детей группы риска».</p>
<p> </p>
<p>Помимо этого в работе секции приняли участие: председатель Комитета Совета Федерации Федерального Собрания РФ по социальной политике Валентина Александровна Петренко, прокурор отдела социальной поддержки детей с ограниченными  возможностями, профилактики трудной жизненной ситуации детей Министерства здравоохранения и социального развития РФ Наталья Владимировна Степанова, заместитель директора Института социального служения РГСУ, к. пед. н., доцент Олег Викторович Решетников.  </p>
<p><br/>В заключение заседания участники секции пришли к выводу, что для решения проблем сиротства, беспризорности и помощи малообеспеченным семьям необходима государственная финансовая поддержка имеющимся начинаниям в этой области, так как духовно–нравственное воспитание подрастающего поколения, которое старается сегодня осуществлять Церковь на местах, уже дает позитивные результаты.</p>

<br/>
<i>По материалам сайта <a href="http://prokimen.ru/">Prokimen.ru</a>.</i>
<br/>
Другие документы с XIV Рождественских чтений можно почитать <a href="/archive/1ea3165b88516935">здесь</a>.


<br/>
<br/>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/94fd5a9971e1542b','news/2006/2/globalisacia.html','00e3fdb54ec1bcde72918de4365a262e0b8f5b1658b19de368696baee1d41be9','Резолюция секции "3.3. Глобализация: векторы разрушения и пути защиты".','<h2>XIV Рождественские чтения в Москве (2006 г.).</h2>
<h2>Резолюция секции 3.3. "Глобализация: векторы разрушения и пути защиты".</h2>
<br/>
В рамках XIV международных образовательных Рождественских чтений на секции "Глобализация: векторы разрушения и пути защиты" состоялось обсуждение наиболее острых проблем развития современного русского общества. Большинство участников секции определило свое отношение к глобализации, как к процессу целенаправленного уничтожения уникальной русской православной цивилизации.<p>
Не выступая против свободного развития культурных и социально-экономических контактов между странами и народами, участники секции выявили агрессивную сущность как многих предлагаемых нам планов "по интеграции России в мировое сообщество", так и методов их осуществления.</p><p>
В сообщениях участников секции приводились многочисленные примеры, свидетельствующие о преднамеренном растлении детей России "молодежными" СМИ, компьютерными играми, рок- и поп-культурой, различными "просветительскими программами" неправительственных организаций. Докладчики и слушатели обеспокоены неослабевающим натиском "политики реформ" на многие сложившиеся в нашем обществе традиции, на устоявшиеся в своих формах государственные и общественные институты. Нас не устраивает, что комментарии и обоснования проводимых изменений чаще всего говорят нам лишь о технической стороне дела, об экономической "цене вопроса". Государство, как нам представляется, в собственных интересах могло бы на какое-то время объявить мораторий на все образовательные инициативы, особенно связанные с деятельностью российских и международных негосударственных фондов. Ведь намеренное невнимание к духовному и историческому развитию русского народа и других народов России не только лишает реформы успеха, но и вызывает массовое отторжение, готовит стихийный социальный взрыв, которым с радостью воспользуются очередные оранжевые революционеры.</p><p>
Прослушав предложенные доклады и обсудив их, участники секции пришли к следующим выводам.</p><p>
Следует всячески приветствовать инициативы государства по ограничению финансирования и деятельности "неправительственных общественных объединений". В то же время, считаем необходимым: </p><p></p><ul>
	<li>еще жестче контролировать "независимые общественные структуры", призывающие к дальнейшей модернизации общества и страны;</li>
	<li>остановить цифровую стандартизацию населения России, признать недопустимость массового использования электронных устройств (чипов) и биометрических данных с целью каталогизации людей, т.к. это может узаконить не только постоянный контроль, но и прямое управление человеком, ведущее к гибели его души и разрушению тела;</li>
	<li>изменить порядок реформирования ключевых идеологических отраслей: культуры и образования, взяв за основной ориентир соответствие религиозным и культурным традициям народов России;</li>
	<li>начать работу по созданию и законодательной поддержке общественных экспертных структур, наделенных полномочиями прекращать деятельность безнравственных и растлевающих СМИ, особенно "детских";</li>
	<li>остановить продвижение в судебную практику корпуса законов о "ювенальной юстиции", оцениваемой нами, как провокация, подрывающая связь между поколениями граждан России (для православных христиан "ювенальная юстиция" неприемлема еще и потому, что вступает в грубое противоречие с Пятой Заповедью: "Чти отца своего и матерь свою…");</li>
	<li>поставить под контроль научной общественности внедрение положений Болонской конвенции в систему российского образования;
	</li><li>остановить коммерциализацию и приватизацию учреждений культуры, особенно музейных коллекций, представляющих национальное достояние.</li></ul><div>
	<br/> <a href="http://prokimen.ru/"><em>Отдел религиозного образования и катехизации РПЦ</em></a></div><br/>

<br/>
Фотографии с секции "Глобализация: векторы разрушения и пути защиты" можно посмотреть <a href="/gallery/album-7f426f29cefeaac2">здесь</a>.
<br/>
Доклад президента славянского фонда России, заслуженного работника культуры РФ, члена Общественной Палаты РФ Г.В. Боголюбовой "Славянская культура в эпоху глобализации" можно почитать <a href="/archive/4dd23558bbde492b">здесь</a>.
<br/>
Другие документы с XIV Рождественских чтений можно почитать <a href="/archive/1ea3165b88516935">здесь</a>.


<br/>
<br/>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/b0776ac1eee64c4e','news/2006/2/internet.html','088f1cf6077bf375b03af5e55dc5864995a74d2dcac76cfb6d0ef690263c4a4d','Возможности Интернета как средства религиозного образования: электронные библиотеки.','<h2>XIV Рождественские чтения в Москве (2006 г.).</h2>
<h2>Секция "Возможности Интернета как средства религиозного образования: электронные библиотеки".</h2>
<br/>
Секция "Возможности Интернета как средства религиозного образования: электронные библиотеки" проходила 2-го февраля в храме  Благовещения Пресвятой Богородицы в Петровском парке. Председатель секции - иерей Димитрий Лин, сотрудник Отдела религиозного образования и катехизации РПЦ. Кураторы секции - Дятлов Александр Викторович (портал «Россия Православная»); Мазуренко Иван Леонидович (каталог «Православное Христианство.ru»).<p>
На заседании этой секции объявили, что в январе 2006 года представителями известных православных интернет-проектов Рунета было создано <b>Сообщество православных веб-разработчиков.</b></p>
<p>«Православный Интернет, - говорится в официальном сообщении, - растет количественно и качественно. Появляются новые интересные сайты православной направленности, создаются совместные проекты и специализированные сообщества веб-разработчиков для их реализации, происходит выработка общих подходов к развитию православного сектора Рунета. Традиционно итоги развития православного Интернета за год подводятся на интернет-секции Рождественских образовательных чтений.</p>
<p>Наше Сообщество - это инициативная координационная группа, в которую вошли люди, многие годы совместно работавшие в православном интернет-пространстве».</p>
<p>В официальном коммюнике также  сообщается, что Сообщество ставит перед собой следующие основные задачи:</p>
<ul>
	<li>подготовка и проведение ежегодной интернет-секции международных Рождественских образовательных чтений; </li>
	<li>подготовка и проведение конференций, круглых столов, семинаров, конкурсов и иных мероприятий, связанных с православным Интернетом; </li>
	<li>координация деятельности православных веб-разработчиков посредством создания и поддержки специализированных технических форумов, почтовых рассылок и т.п.; </li>
	<li>создание совместных интернет-проектов и сервисов, выработка общих подходов и стандартов работы православного Интернета; </li>
	<li>представление интересов православного интернет-сообщества в церковных, государственных и иных структурах. </li></ul>
<p>Официальный сайт Сообщества православных веб-разработчиков расположен по адресу: <a href="http://www.orthonet.ru/"><b><u>http://www.orthonet.ru/</u></b></a></p>
<p>Участники Сообщества:</p>
<p><b>священник Максим Обухов</b>, "<a href="http://pms.orthodoxy.ru/"><u>Православный медицинский сервер</u></a>" (<a href="http://pms.orthodoxy.ru/"><u>pms.orthodoxy.ru</u></a>),</p>
<p><b>Волков Андрей</b>, "<a href="http://portal.canto.ru/"><u>Православное литургическое сообщество</u></a>" (<a href="http://portal.canto.ru/"><u>portal.canto.ru</u></a>), администратор,</p>
<p><b>Дятлов Александр</b>, сервер бесплатного хостинга "<a href="http://www.orthodoxy.ru/"><u>Россия Православная</u></a>" (<a href="http://www.orthodoxy.ru/"><u>www.orthodoxy.ru</u></a>), администратор,</p>
<p><b>Мазуренко Иван</b>, каталог "<a href="http://www.hristianstvo.ru/"><u>Православное Христианство.ru</u></a>" (<a href="http://www.hristianstvo.ru/"><u>www.hristianstvo.ru</u></a>), главный редактор,</p>
<p><b>Малышев Григорий</b>, <a href="http://www.grigory.ru/"><u>www.grigory.ru</u></a>, веб-дизайнер,</p>
<p><b>Массалитин Максим</b>, портал "<a href="http://www.pravoslavie.ru/"><u>Православие.Ру</u></a>" (<a href="http://www.pravoslavie.ru/"><u>www.pravoslavie.ru</u></a>), технический редактор,</p>
<p><b>Цыпин Дмитрий</b>, проект "<a href="http://days.pravoslavie.ru/"><u>Православный календарь</u></a>" (<a href="http://days.pravoslavie.ru/"><u>days.pravoslavie.ru</u></a>).</p>
<p><b>Шин Марина</b>, "<a href="http://fonts.improvement.ru/"><u>Сообщество славянской типографики</u></a>" (<a href="http://fonts.improvement.ru/"><u>fonts.improvement.ru</u></a>).</p>

<br/>
<i>По материалам сайта Православие.RU.</i>
<br/>
Другие документы с XIV Рождественских чтений можно почитать <a href="/archive/1ea3165b88516935">здесь</a>.


<br/>
<br/>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/91306f71d81d3c70','news/2006/2/rasputin.html','e72930db4ea607fb6d419d997a2892b810c1d283ef4790de56e07cede4cd4a6d','Доклад В.Г. Распутина.','<h2>XIV Рождественские чтения в Москве (2006 г.).</h2>
<h2>Доклад писателя Валентина Распутина.</h2>
<br/>
<p>«Велико незнание России посреди России». Эти бессмертные слова Гоголя не только не устарели - они приобретают в последнее время какой-то фатальный смысл и вполне могут быть подняты над зданием Министерства образования РФ и как оценка успеваемости по этому предмету, и как напутствие, с каким оно, Министерство образования, могло бы пойти на преодоление этого незнания. С еще большим основанием гоголевские слова могли бы быть водружены над зданием Правительства России, но речь сейчас о школе, об образовании, о наших надеждах на завтрашний день.</p>
<p>Велико незнание России, велико непонимание ее и велико уже ее неузнавание. «Эти бедные селенья, эта скудная природа - край родной долготерпенья, край ты русского народа!» - картина, конечно, безрадостная, но не безнадежная, тайно светившая обещанием будущих перемен и «в наготе своей смиренной», которую не поймет и не оценит «гордый взор иноплеменный». Сегодня этот «гордый взор иноплеменный» со злорадством перемещается в нас.</p>
<p>Удивительно, как имя, название, звучание любого дела и учреждения, тем более учреждения, представляющего собой один из основных и жизнетворных органов государственного организма, как это преломленное название способно неизбежно перейти в суть учреждения и преломить его назначение. Было когда-то Министерство народного просвещения и просвещало младые поколения, давало им вместе с науками тепло отеческого наставления и отеческой веры, напитывало родным духом и расчищало отечественные родники с живой водой. Вероятно, это просвещение не было идеальным и не было полным, но по направленности, по задачам своим оно было верным — помочь наполниться своим и родным настолько, чтобы вместе с физическим возрастанием без болезненных наростов шло возрастание духовное, т.е. заложить прежде в личность национальный камертон, а уж затем пускать ее в море знаний.</p>
<p>Сейчас у нас Министерство образования, сохранившее свою вывеску еще с советских времен. Как бы не скрывающее своей цели преобразовать, перестроить, переоснастить поступающие в его распоряжение души на принятую стандартную колодку. При коммунизме это была идеологическая колодка и привела она к такому уродливому явлению, как «образованщина», которое в конце концов и привело прежнюю государственную систему к трагическим последствиям. Теперь эта колодка рыночная. При коммунизме почва не отвергалась окончательно, хотя использовался только верхний ее слой; теперь и почва, традиция, вековое народное бытие подвергаются тотальной и безжалостной обработке, чтобы не повторить ошибок коммунизма, когда из них чудом принялась прорастать, казалось бы, окончательно вбитая в прошлое тысячелетняя Россия.</p>
<p>В этом и суть навязанных нам реформ: выдернуть, как морковку, современную Россию из России глубинной, придать ей товарный вид и поставить за прилавок.</p><p>Пушкин сказал о Петре:</p>
<p>«Не презирал страны родной -</p><p>Он знал ее предназначенье».</p>
<p>« В самом деле, - писал В.Розанов в статье «Представление о России в годы учебной реформы» (учебная реформа того времени и дала Розанову толчок поразмышлять шире о путях российских реформ) в самом деле, успех реформы Петра Великого - в том, что «препобедила всякую тьму», заложен был не только в силе, которую дало ему его положение, и не в одной его огромной решимости, но и в этом особенном его отношении к преобразуемой стране, на которое указал поэт... Петр не исчужа пришел к нам, он встал к России не в положение инородной силы... « А о Петре ведайте, что жизнь ему не дорога; жила бы и цвела Россия» - так в памятных словах перед Полтавой он определил себя, указал служебное, покорливое, второстепенное свое значение около России. Из этого взгляда на себя вытекла простота его приемов. Он боролся с Россией, но... на русской же почве; с нравами, но</p>
<p>русским же нравом; с обычаем, но не покидая русской своеобычности; и, наконец, он сам, он весь в лице своем, движениях, манере был новый русский быт, и только более свежий и, главное, более правдивый, чем тот окаменевший в своей условности и формализме прежний быт... Россия старая, Россия предания оказалась бессильной против него, потому что он не хотел и не требовал от нее ничего, кроме правды в ней же самой, в ее же вере, в ее притязаниях...»</p>
<p>Но Пушкин, согласившийся с Петром, и сам был реформатором. Всякая внутренняя реформа, как исправление сложившегося порядка вещей, который становится громоздким и неуклюжим, происходит в свое время, словно бы позволением свыше. Трудно представить, чтобы державинская ода «Бог», как и оды Ломоносова и ранние оды Жуковского, были произнесены пушкинским слогом, без той торжественности и колокольного звона в поэзии, который был духом XVIII века. Нельзя представить, чтобы «Слово о полку Игореве», наша национальная святыня, звучала бы как-то иначе, чем на языке своего времени, в глубинах нашего сознания этот язык сохранился, и мы вспоминаем его тотчас же, как переносимся в XII век, а все множественные переводы «Слова...» последних десятилетий вызваны не разъяснением смысла, который давно разъяснен, а желанием прикоснуться к этой святыне авторским пером и взять уроки мастерства.</p>
<p>Иван Ильин, говоря о Пушкине, как реформаторе языка, отмечает, что он, Пушкин, «нашел точную меру, верный критерий, чтобы от многого отказаться, но и многое сохранить, и ровно столько, сколько нужно». «Пушкин, - продолжает Ильин, - один из тех, кому по плечу любая свобода и оторванность от корней, поскольку они обладают материей и силой, чтобы независимо и свободно укорениться в Боге».</p>
<p>Но чтобы «укорениться в Боге», оторванность от почвы и не нужна, от почвы к Богу ближе. Вообще вся наша дворянская литература XIX века, и в особенности поместного дворянства, на удивление почвенна - и Толстой, и Тургенев, и Бунин, но это уже удобренная просвещением почва, нагретая не только солнышком, но и культурой, не потерявшая тем не менее своего природного состава. «Что за прелесть эти сказки! Каждая есть поэма!» -воскликнул Пушкин, слушая Арину Родионовну. Он-то воскликнул, и восклицание это дошло до нас, но как важно, чтобы в школе оно прозвучало с той же интонацией, искренностью, радостью и удивлением, с какими было произнесено поэтом.</p>
<p>Сохранились записи Ф.М.Достоевского при пересечении им пограничной станции по пути в Европу, имеющие отношение к тогдашнему образованному классу. Достоевский размышляет: «Как еще не переродились мы окончательно в европейцев?.. Ведь не няньки же и мамки наши уберегли нас от перерождения. Ведь грустно и смешно в самом деле подумать, что не было бы Арины Родионовны, няньки Пушкина, так, может быть, не было б у нас Пушкина. Ведь это вздор? Неужели же не вздор? Вот теперь много русских людей везут воспитываться во Францию; ну что, если туда увезли какого-нибудь другого Пушкина - там у него не будет ни Арины Родионовны, ни русской речи с колыбели? А уж Пушкин ли не русский был человек! Ведь это пророк и провозвестник. Неужели же в самом деле есть какое-то химическое соединение человеческого духа с родной землей, что оторваться от нее ни за что нельзя; и хоть и оторвешься, так все-таки назад воротишься».</p>
<p>Прошло полтора столетия, и слова Федора Михайловича «хоть и оторвешься, так все-таки назад воротишься» потеряли свой утвердительный смысл. Возвращаются изредка и ныне, но возвращаются с заграничными паспортами, как послы чужих порядков, для того, чтобы и в России отрывать от России,</p>
<p>«Есть в природе закон, - это опять из статьи В.Розанова о принципах образования, - есть закон, по которому два луча света, известным образом направленные, взаимно интерферируются и вместо того, чтобы производить усиленное освещение, производят темноту; есть нечто подобное и в душевной  жизни  человека:  в  ней  также  интерферируются  образующие впечатления, если они противоположны по своему типу, и вместо того, чтобы просвещать ум и сердце, погружают их в совершенный мрак. Это мрак хаоса, когда сведения есть, когда знаний много и, однако, нет из них ни одного дорогого, не осталось и тени веры во что-нибудь, убеждения, готовности, потребности, - кто теперь не узнает его в себе, не скажет: это - я, это - моя пустота».</p>
<p>Куда современней и злободневней: это - я, это - моя пустота. Образование наше строится по принципу подобных взаимоисключающих и взаимопоглощающих лучей, один из которых традиция, остатки традиции, это я, и второй - агрессивная инновация, это моя пустота. Казалось бы, образование - слуга двух господ, однако симпатий своих оно не скрывает и все решительней дает понять «старой закваске», что права ее на молодое поколение подходят к концу. И вот уже в школьных программах напротив одного ряда другой, несовместимый с первым и приготовленный для его замещения: напротив Пушкина «свой Пушкин», к примеру, Бродский, напротив Есенина «свой Есенин», к примеру, Высоцкий, напротив Достоевского - Сорокин, напротив Толстого с «Войной и миром» - Войнович с «Чонкиным», напротив Белинского «свой Белинский», к примеру, Ерофеев... Я говорю «к примеру», потому что имена второго ряда могут меняться, но ни в коем случае не меняется сама его духовная составляющая. Фигуры эти, разумеется, могут быть в литературном процессе, и они там есть, но зачем же их включать в рацион материнского молока, ибо школьное образование и есть материнское молоко, продолжающее необходимое кормление с пеленок, и если оно не отвечает этому назначению и этому составу, если оно превращено в молоко хищной волчицы - так чего же тогда и ждать?!</p>
<p>Рука вершителей образования поднимается уже и на «Евгения Онегина», и на «Героя нашего времени», и на «Тараса Бульбу». Стандарты по литературе все больше и больше теснят Пушкина, Тютчева, Фета, Некрасова, Блока,    Есенина,    выброшены    «Конек-Горбунок»    Ершова,    «Аленький  цветочек» Аксакова, «Снегурочка» А.Толстого, не стало Кольцова, прежних народных былин и сказок. Подмены, подмены, подмены... «Мы сохраним тебя, русская речь, великое русское слово!» - поклялась в блокадном Ленинграде Анна Ахматова, тоже теснимая теперь в школе, - и тогда от внешнего врага действительно сохранили, потому что учились по старым учебникам.</p><p>«... возврат к национальным традициям - вот истинная новизна для нашего времени», - сказал Георгий Свиридов, но сказал, кажется, уже в пустоту, почти никто его не услышал.</p>
<p>Чтобы прикрыть и оправдать безграмотность, вводят тесты-угадайки; чтобы не обнаруживать хитроумных нарядов школьной экипировки, не способной прикрыть дыры, притащили из чужих краев единый экзамен. А с родины этого изобретения, этого единого для выпускников школ и поступающих в университеты, все чаще звучат крики о беде: тамошние Митрофанушки и после университетов не умеют писать и едва-едва читают по складам. Причину видят в отступлении от фундаментального образования в сторону прикладного, хотя она, конечно, глубже и кроется в самом обществе, но ведь и у нас это прикладное и непрофильное густым забором, через который трудно продраться, огораживается теперь от основного. «Зачем ума искать и ездить так далеко?» Нет ответа на эти классические вопросы, а есть задание и есть его исполнение. И еще: «Русь, куда ж несешься ты? Дай ответ. Не дает ответа». Кто мог бы представить, что слова эти, должные говорить о величии России, могут быть применены к ее возвратному ходу, к пресмыкательству перед другими народами и государствами, которые прежде уважительно посторанивались и уступали ей дорогу!</p>
<p>Еще Ушинский говорил о необходимости сделать русские школы русскими. Стало быть, и в его время в этом была потребность. Сделать русские школы русскими - не значит уткнуться в русское и ничего больше не признавать,   мы   шире   своей   колыбели,   и   об   этом   прекрасно   сказал Достоевский в своей пушкинской речи. Но для того, чтобы принять в себя богатство мировой культуры и науки не для складирования только, а для питания и развития, материя души у русского человека должна быть русской и православной. Такими были в совершенстве своей личности Ломоносов, Менделеев и Вернадский, Пушкин и Тютчев, Толстой и Достоевский, Аксаковы и Киреевские. Русскими остались тысячи и тысячи ушедших на чужбину после гражданской войны, удивляя просвещенные страны, такие, как Франция и Германия, неповрежденностью и цельностью своих ярких талантов. « А за то, что нас Родина выгнала - мы по свету ее разнесли» - да, разнесли и души, и песни, и особенности нашего быта, и уживчивость, и говор, и веру. Там, на чужбине, созданы были и «Жизнь Арсеньева», и «Лето Господне» с «Богомольем», и многое другое, без чего нашу культуру и не представить.</p>
<p>В воспоминаниях о Бальмонте Шмелев записывает: « Лет шесть, по полугоду мы жили рядом... сидели на излучине у речки - тенистые берега, коряги, сосны, пески и кулики... Я слышал о России, все чаще о России. Мы ее искали, вспоминали... Осень... близка полночь... Вдруг шорох, неурочные шаги... И оклик тихо: «Вы еще не спите?» А, ночные! Еще не спим. И мы беседуем, читаем. Он - новые сонеты, песни... Я - «Богомолье», приоткрываю детство, вызываю. Мы забывались, вместе шли... в Далекое Святое, дорогое».</p><p>И кто бы мог представить, что пройдут годы, и мы, не покидавшие Родины, будем так же тосковать о России посреди России, хвататься за нее, гонимую, искать заклинающие слова, и замолкать в отчаянии. А вернувшийся на Родину в гробу Иван Сергеевич Шмелев мог бы гордиться тем, что его «Лето Господне» предложено теперь и школе, если бы... если бы школа имела один голос, одно направление, как в его детстве.</p>
<p>Русский язык, отечественная словесность и отечественная история -когда бы оберечься этим триединством в их нераздельности, да еще с молитвой, - встали бы мы на путь спасения.</p>
<p> Хрестоматийные слова Тургенева о русском языке хорошо известны, мы в свою пору заучивали их наизусть, и я бы не стал их повторять, если бы не отчетливое ощущение, что именно для нашего, настоящего времени и вызрели они в полном смысловом звучании. «Во дни сомнений, во дни тягостных раздумий о судьбах «моей Родины (разве мы не на пике этих сомнений и раздумий?) ты один мне поддержка и опора (разве не так?) о великий, могучий, правдивый и свободный русский язык! Не будь тебя - как не впасть в отчаяние при виде всего, что совершается дома?!». Не будь тебя -кажется, и дыхания уже не было бы... Как это верно и какая это живительная поддержка всех поколений русского человечества, которую не оболгать и не запретить, не спрятать и не убить, хотя и пытаются оболгать, хотя и пытаются переговорить и перекричать иными наречиями, зачернить грубостью и дикостью.</p><p>И все это было бы ничего, не опасно и никакого вреда нашему языку принести не могло бы... если бы мы читали. А читают у нас все меньше. Если бы, как в чистилище, заглядывали мы каждый день в книгу безупречной чистоты и восстанавливали свое дыхание и кровообращение, свое богоданное чутье на хорошее и плохое... Чтение доброго и прекрасного, вздымающего душу, - это тоже молитва, пусть и мирская, но совсем теперь близкая к божьей...</p>
<p>Пушкин во имя красоты, гибкости и чуткости русского языка снял с него некоторую оскомину церковно-славянского, но не вывел из храма и умел настроить свою лиру на молитвенный лад. Этот лад не покидал потом никого из наших больших мастеров, однако, требовал все той же настройки. Шмелева нельзя назвать реформатором языка, но в свое суровое время он сумел придать ему редкую, не бывалую дотоле, дружественность, ласку и даже умильность - точно сам язык, пораненный во вражде и войнах, высмотрел Шмелева в каких-то дальних и укромных своих палестинах и вручил ему этот дар всегда теплого и сердечного звучания. Иван Шмелев -это Алеша Карамазов в русском литературном братстве XX века, в котором,</p>
<p>как в романе Достоевского, были разные персонажи, - Алеша, явивший монастырскую душу всепонимания и прощения.</p>
<p>Воистину это волшебство: нет ничего в человеке, ни в чувствах его и мыслях, ни в самых потайных движениях души, ни во вздохе его и взгляде, ни в минуты отрады или тоски, которые бы наш язык не назвал. Нет решительно ничего ни в человеке, ни вовне его, перед чем бы он остановился в бессилии: нет, не могу. Он может все, длань его объемлет и малое, и большое, и для тех, кто принят им в его царство, он не инструмент, как легкомысленно полагают, а учитель и духовник, всемогущий владыка несметного богатства. Не знаю, есть ли в мире еще язык, подобный нашему; судя по почтению и удивлению, с какими относятся всюду к русской литературе, пожалуй, и нет. Мы счастливые избранники, и не хочется даже предполагать, будто мы потеряли способность понимать, что нам дано, и утратили чувствительность к красоте и силе нашего языка, это было бы самоубийством.</p><p>В пору моего школьного ученичества было принято и заучивать большие отрывки из программных литературных произведений, и зачитывать их перед классом. Никогда не забуду своего неожиданного и счастливого преображения, происшедшего со мною, когда вызвали меня к доске прочитать отрывок из рассказа И.С.Тургенева «Певцы».</p>
<p>«Он пел (он - это Яков, мужик, в певческом поединке взявшийся исполнять народную «Не одна во поле дороженька пролегала»). Он пел, и от каждого звука его голоса веяло чем-то родным и необозримо широким, словно знакомая степь раскрывалась перед нами, уходя в бесконечную даль. У меня, я чувствовал, закипали на сердце и поднимались к глазам слезы; глухие, сдержанные рыданья внезапно поразили меня... Я оглянулся - жена целовальника плакала, припав грудью к окну. Яков бросил на нее быстрый взгляд и залился еще звонче, еще слаще прежнего; Николай Иванович потупился, Моргач отвернулся; Обалдуй, весь разнеженный, стоял, глупо разинув рот; серый мужичок тихонько всхлипывал в уголку, с горьким шепотом покачивая головой; и по железному лицу Дикого-Барина, из-за совершенно надвинувшихся бровей, медленно прокатилась тяжелая слеза; рядчик поднес сжатый кулак ко лбу и не шевелился...»</p>
<p>Дома, готовя урок, я прочитывал этот отрывок спокойно, но перед классом, произнося его, я вдруг перенесся туда, в этот кабачок, где звучала песня, и донесшийся въяви голос Якова вдруг пронзил меня, сердце мое захолонуло от восторга, словно бы проклюнулось, хватило воздуха, и к глазам тоже стали подниматься слезы, голос мой сорвался и умолк... Потом те же счастливые слезы проникновения в родное и глубинное я испытал при чтении рассказа И.А.Бунина «Косцы», где рязанские мужики за покосным трудом, встав в ряд и размашисто водя литовками, пели в голос... Как пели, как пели, вынося и вздымая в небеса какое-то неслыханное счастье быть русским человеком... И до сих пор поют, когда находятся слушатели. Как много подобного чуда, подобного волшебного прозрения души в нашей литературе! Это больше, чем художественность - это - редчайшее постижение заложенной в наш народ тайны.</p>
<p>Я решаюсь процитировать и себя, это отрывок из повести «Дочь Ивана, мать Ивана». Решаюсь, потому что для меня это не случайные слова, я думал над    ними    и    вложил    в    них    и    свою    коленопреклоненность    перед нашим языком.</p>
<p>«... когда звучит в тебе русское слово, издалека-далеко доносящее родство всех, кто творил его и им говорил; когда великим драгоценным закромом, никогда не убывающим и не теряющим сыта, содержится оно в тебе в необходимой полноте, всему-всему на свете зная подлинную цену; когда плачет оно, это слово, горькими слезами уводимых в полон и обвязанных одной вереей многоверстовой колонны молодых русских женщин; когда торжественной медью гремит во дни побед и стольных праздников; когда безошибочно знает оно, в какие минуты говорить страстно и в какие нежно, приготовляя такие речи, лучше которых нигде не сыскать, и как напитать душу ребенка добром, и как утешить старость в усталости и печали - когда есть в тебе это всемогущее родное слово рядом с сердцем и душой – вот тогда ошибиться нельзя. Оно, это слово, сильнее гимна и флага, клятвы и обета; с древнейших времен оно само по себе непорушимая клятва и присяга. Есть оно - и все остальное есть, а нет - и нечем будет закрепить самые искренние порывы».</p>
<p>Вольно или невольно, это особый разговор, мы подошли сегодня к черте, когда школа становится не частью жизни, одной из многих частей, а последней надеждой на наше национальное существование в мире. Никогда еще так не нуждалась школа в грамотном учителе - грамотном не только в своем предмете, но прежде всего и свыше всего, если так можно сказать, в науке отечественного обоняния и осязания, с которых начинается гражданство. Школьное образование сегодня - это служение, и служение тяжкое до самоотвержения и креста, и кто не готов к нему, тому лучше отойти в сторонку и заняться другим делом. Сегодня еще не поздно, есть все признаки того, что и со школьных парт, и в вузовских аудиториях чают и ждут такого учителя. В последнее время мы часто вспоминаем нижегородское ополчение, спасшее Россию в Смуту XVII века - новая смута теперь закрадывается в нас самих, в народ наш, пришла пора вставать против нее, мобилизуя все сохранившиеся у нас здоровые силы. Хватит оглядываться с опаской, что подумают о нас, хватит - надо думать о своем спасении, никто в этом жестоком мире нам его не подарит. Как говорил Достоевский: «как только мы почувствуем себя русскими и православными, тотчас все и устроится».</p><div><a href="http://prokimen.ru/"><em>Отдел религиозного образования и катехизации РПЦ</em></a></div><br/>

Другие документы с XIV Рождественских чтений можно почитать <a href="/archive/1ea3165b88516935">здесь</a>.


<br/>
<br/>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/7830cb7a627e2888','news/2006/2/rok.html','84b5de25283e151f135624a79913482bbd13f005498d75cd678cd747e6c97f7f','Секция "Православие и молодежная субкультура".','<h2>XIV Рождественские чтения в Москве (2006 г.).</h2>
<h2>Секция "Православие и молодежная субкультура" (1-2 февраля 2006 г.).</h2>
<br/>
Секция "Православие и молодежная субкультура" проводилась, как обычно, в домовом храме св. мч. Татианы при МГУ им. М. В. Ломоносова.<p>
Сопредседателями секции были протоиерей Максим Козлов, настоятель храма св.мч. Татианы при МГУ им. М. В. Ломоносова; диакон Андрей Кураев, профессор МДАиС; иерей Максим Первозванский, гл. редактор православного молодежного журнала «Наследник», духовник православного молодежного объединения «Молодая Русь». Куратором - Квятковский Вадим Юрьевич, руководитель православных просветительских программ.</p><p>
1 февраля основной темой для обсуждения был вопрос, из года в год поднимающийся на этой секции: проповедовать или нет на рок-концертах. Как и раньше, мнения высказывались диаметрально противоположные.</p><p>
Игумен Сергий (Рыбко), иерей Олег Стеняев, диакон Андрей Кураев выступали  за присутствие священника на концертах, считая, что это идет на пользу молодежи, среди которой встречаются те, кто считает себя православным.</p><p>
Примером явил себя солист группы "Гроссмейстер" Тимур Ведерников, который тут же и выступил. Начал он с того, что напомнил слушателям о том, что он именно тот, кто в мюзикле "Нотр-Дам де Пари" пел о желании отдать душу дьяволу, однако он сам - человек православный.</p><p>
Негативное восприятие проповеди на рок-концертах выразили, в частности, протоиерей Максим Козлов, иерей Максим Первозванский, иерей Андрей Близнюк. Последний приводил примеры того, как священники, увлекаясь эстрадным поприщем, в конце концов, выступают скорее как поп-звезды, нежели как священнослужители. Он призывал не опускаться до дешевой стилизации и популистких выступлений, а поднимать молодежь до истинных культурных ценностей. Критикуя проповеди перед рок-концертами о. Андрея Кураева, он ссылался на такое фразы в его адрес от лица тех, кому о. Андрей Кураев проповедует: "Под нас косит".</p><p>
Как и на предыдущих Рождественских чтениях, к единому мнению прийти так и не удалось, что, в общем-то, не удивительно.

<br/>
О заседании, прошедшем 2-го февраля, можно почитать <a href="/archive/ff815dc41c51fdb4">здесь</a>.
<br/>
Фотографии с секции "Православие и молодежная субкультура" можно посмотреть <a href="/gallery/album-359113b38e1ac84c">здесь</a>.
<br/>
Другие документы с XIV Рождественских чтений можно почитать <a href="/archive/1ea3165b88516935">здесь</a>.


<br/>
<br/>


</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/ff815dc41c51fdb4','news/2006/2/rok2.html','2b38891560e6cb604d4bc17cdf9683a1311b384dd9480675249f0819555f8852','Секция "Православие и молодежная субкультура".','<h2>XIV Рождественские чтения в Москве (2006 г.).</h2>
<h2>Секция "Православие и молодежная субкультура" (1-2 февраля 2006 г.).</h2>
<h3>Заседание 2-го февраля.</h3>
<br/>
Православная Церковь в своей миссионерской деятельности должна остерегаться попасть в ловушку обмирщения, убежден настоятель домового храма МГУ протоиерей Максим Козлов.<p></p><p>Выступая на секции XIV Рождественских чтений "Православие и молодежная субкультура", он отметил, что сегодня в православной миссионерской среде "бытует определенный субкультурный оптимизм, когда мы полагаем, что всю околоцерковную культуру можно воцерковить", сообщает <a href="http://www.interfax-religion.ru/">«Интерфакс-Религия»</a>.</p><p>Однако, по его мнению, далеко не всякая культура поддается воцерковлению. "Опыт Церкви усваивал далеко не всякое новое явление, а лишь такое, духовная значимость которого не вызывает вопросов". </p><p>Поэтому миссия Православной Церкви в современной массовой культуре, полагает отец Максим, не может быть безоглядной. </p><p>"Настоящие кумиры современной молодежи – это не столько рок-музыканты Кинчев и Шевчук, заявляющие о своей приверженности Православию, сколько Филипп Киркоров, Верка Сердючка и "Фабрика звезд". Насколько возможно православному священнику проповедовать на их концертах? Большой вопрос, необходимо ли присутствующей аудитории евангельское свидетельство", – сказал священник.</p><p>По его словам, тенденция к "расширению" под изменяющиеся условия внешнего мира дважды проявилась в истории Церкви ХХ века: "это, во-первых, обновленчество – как тенденция расширения в советскую действительность и, во-вторых, экуменизм". </p><p>В качестве примера отец Максим привел печальный, по его словам, миссионерский опыт западных Церквей минувшего столетия, приведший не к притоку верующих в храмы, а к очевидному обмирщению церковной традиции.</p><p>"Как известно, Иоанн Павел II стал папой, который собирал на стадионах миллионы, но при котором опустели храмы. Не дай Бог нашему духовенству и нашей Церкви дойти до такого", – заявил отец Максим.</p><br/>

<br/>
О заседании, прошедшем 1-го февраля, можно почитать <a href="/archive/7830cb7a627e2888">здесь</a>.
<br/>
Фотографии с секции "Православие и молодежная субкультура" можно посмотреть <a href="/gallery/album-359113b38e1ac84c">здесь</a>.
<br/>
Другие документы с XIV Рождественских чтений можно почитать <a href="/archive/1ea3165b88516935">здесь</a>.
<br/>
<i>Материал взят с сайта Православие.RU.</i>


<br/>
<br/>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/1ea3165b88516935','news/2006/2/rozhd-tcheniya06.html','04ac6d162765672c77f5f4354fb296a1c9a81744af6560819072ffbeb314bed6','XIV Международные  Рождественские чтения в Москве (23-29 января 2005 г.).','<h2>XIV Международные Рождественские общеобразовательные чтения в Москве (29 января - 4 февраля 2006 г.).</h2>

<a href="/archive/4dd23558bbde492b">Доклад президента славянского фонда России, заслуженного работника культуры РФ, члена Общественной Палаты РФ Г.В. Боголюбовой "Славянская культура в эпоху глобализации</a>.
<br/><br/>
<a href="/archive/94fd5a9971e1542b">Резолюция секции  "3.3. Глобализация: векторы разрушения и пути защиты"</a>.
<br/><br/>
<a href="/archive/71f111e517cd0cb9">Секция "2.6. В России все дети – наши. Проблемы беспризорности"</a>.
<br/><br/>
<a href="/archive/91306f71d81d3c70">Доклад писателя В. Г. Распутина"</a>.
<br/><br/>
<a href="/archive/7830cb7a627e2888">Секция "6.10. Православие и молодежная субкультура". Заседание 1 февраля</a>.
<br/><br/>
<a href="/archive/ff815dc41c51fdb4">Секция "6.10. Православие и молодежная субкультура". Заседание 2 февраля</a>.
<br/><br/>
<a href="/archive/b0776ac1eee64c4e">Секция "4.15. Возможности Интернета как средства религиозного образования: электронные библиотеки"</a>.
<br/><br/>

Фотографии с XIV Международных Рождественских чтений можно посмотреть <a href="/gallery/album-dc44dc519e906e5c">здесь</a>.','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/983888145f20f9f6','news/2007/02/foto-levachovo-07.html','5a044e8f19ea5bf65251cb8b0de2564e6967e07c1fde815a809edd2e2e854ff4','Паломничество в Левашовскую пустошь - место убиения множества санкт-петербургских новомучеников (11 февраля 2007 г.).','<h5>ФОТОГАЛЕРЕЯ</h5>
<h2>Паломничество в Левашовскую пустошь - место убиения множества санкт-петербургских новомучеников (11 февраля 2007 г.).</h2>
<p>Под Санкт-Петербургом находится местечко Левашово. В советское время здесь был полигон, на котором тысячами расстреливали ни в чем не повинных людей. Среди убитых - много тех, кто пострадал Христа ради - прославленных и пока еще непрославленных новомучеников. В день памяти новомучеников Российских уже несколько лет сюда приезжают православные священники со своими пасомыми, чтобы почтить память пострадавших на этом месте за веру во Христа.
</p><p>Мы приехали сюда впервые, но, будем надеяться, не в последний раз.
<br/><br/>

</p><div>

	<img alt="Левашово. Колокол." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/35b0f7cf0dd9ba766658cdf38ab8fa3131d0e12dd24152f31c8f7dc021fada53.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/35b0f7cf0dd9ba766658cdf38ab8fa3131d0e12dd24152f31c8f7dc021fada53.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/35b0f7cf0dd9ba766658cdf38ab8fa3131d0e12dd24152f31c8f7dc021fada53.jpg"/></a>
	Левашово. Поминальный колокол.
	<br/><br/>

	<img alt="Левашово. Крест" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/91e3056286e855be38bb688eeef6df0ba4d07d94fb677ff22984e61d78405c52.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/adf2ca1fcba3dc2965166da11339753549e7889658e8607d81520111b5f939e7.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/adf2ca1fcba3dc2965166da11339753549e7889658e8607d81520111b5f939e7.jpg"/></a>
	Левашово. В Левашовской пустыши много крестов. Этот - в память о расстреленных сестрах Горицкого монастыря.
	<br/><br/>

	<img alt="Левашово. Крест." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/d78a5d841eac6f20fad1c5646e189578234b735803c164bc23908fb5ca25b1ae.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/6d7e2bf3ad5819c9c487fd69f0152d78c60d8131191a441c38d295c48ac5c621.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/6d7e2bf3ad5819c9c487fd69f0152d78c60d8131191a441c38d295c48ac5c621.jpg"/></a>
	Левашово. У этого, центрального, креста обычно служаться заупокойные службы.
	<br/><br/>

	<img alt="Левашовская пустошь. Крест. Поляки." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/14ec1a80e78669d7bb32192ca409d7b5e5da784ee8316f248ad286893297c7a0.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/754253ccc20b6c22405a203ea546eacade2541f20badfa16c0f97ead68e162bb.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/754253ccc20b6c22405a203ea546eacade2541f20badfa16c0f97ead68e162bb.jpg"/></a>
	Левашово. Крест-памятник в память о расстрелянных поляках.
	<br/><br/>

	<img alt="Левашовская пустошь. Крест." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/86a44128ec0b7d92a5c4f6b47b5940a5ed33ca61c81364027b866239f48cd8cc.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/4985f4d150333261b80fbaa6a74be9969125c7f17d28b9e2d097f711385b85f6.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/4985f4d150333261b80fbaa6a74be9969125c7f17d28b9e2d097f711385b85f6.jpg"/></a>
	Левашово. Еще один крест.
	<br/><br/>

	<img alt="Левашовская пустошь. Крест." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/7b0ec94a4ed06b545bd57269a250b36b0e5097e0098470c4b9619365a4d7fb81.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/87a8fa5e16e296455db074cdcf3092d9d6957e54def7dde85cd9be86236c7335.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/87a8fa5e16e296455db074cdcf3092d9d6957e54def7dde85cd9be86236c7335.jpg"/></a>
	И еще,
	<br/><br/>

	<img alt="Левашовская пустошь. Крест." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/979d1a6750f69caf4e7365439149f172183a41faf2faa0021897a5a6b1b6291a.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/80636ed305326caa3f731a53544fd1b054a81c24956af942ed4d8758a2cbea21.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/80636ed305326caa3f731a53544fd1b054a81c24956af942ed4d8758a2cbea21.jpg"/></a>
	и еще...
	<br/><br/>

	<img alt="Левашовская пустошь." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/88e7c48d45912c6449133a6214ddcf99d4698751a19d009db3705b9c624342a1.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/1dc82e8aee5d912cbcc15944058fcd7274c85ee5864136283a4e97e22cbdebcb.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/1dc82e8aee5d912cbcc15944058fcd7274c85ee5864136283a4e97e22cbdebcb.jpg"/></a>
	Левашово. А это наша заупокойная молитва у одного из крестов.
	<br/><br/>

	<img alt="Левашовская пустошь. Свечи." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/51ce048af285549995e4a5f191eaf48f087acf9df979d95a6173f9e910a8f6d1.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/c35c21bfe67a96eab0daae444f242092715e7b9204ac89d3e60538d1040332c9.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c35c21bfe67a96eab0daae444f242092715e7b9204ac89d3e60538d1040332c9.jpg"/></a>
	Левашово. В этот день много было цветов и зажженных свечей.
	<br/><br/>

	<img alt="Левашовская пустошь. Свечи." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/4e874a55436694a4701e61dbd2f4f4f5e855ef5a9f0bbefc8bea33ed66ec598b.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/b4e48d282c051bfa1873695da808be5ffe5b96a632af86a29360c5a14de03fb6.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/b4e48d282c051bfa1873695da808be5ffe5b96a632af86a29360c5a14de03fb6.jpg"/></a>
	Мы тоже поставили свечи.
	<br/><br/>

	<img alt="Левашовская пустошь." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/ba738dd408104334605d919a1fe31248da996e7b11c810ad6344ff0561041bc2.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/4f3df1a4bca91bb66ab73885a461979298065757d02340a110c5ccca31222f33.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/4f3df1a4bca91bb66ab73885a461979298065757d02340a110c5ccca31222f33.jpg"/></a>
	Левашовская пустошь.
	<br/><br/>

	<img alt="Левашовская пустошь. Латыши. Памятник." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/63d7861711cf3d85b49ba120d0aa6becc7af7ce9ee127c2664901b3355fd8bbe.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/1dc82e8aee5d912cbcc15944058fcd7274c85ee5864136283a4e97e22cbdebcb.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/1dc82e8aee5d912cbcc15944058fcd7274c85ee5864136283a4e97e22cbdebcb.jpg"/></a>
	Левашово. Памятник жертвам советского террора от Латвийского общества.
	<br/><br/>

	<img alt="Левашовская пустошь. Эстонцы. Памятник." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/22e09b1f90dff1c2c16d58da9023362316b8f0938a0a6284b4808733503c52c3.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/5b5f1e706346f9143ec43294e102e2635d71992546d11bf77680c79869ae114f.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/5b5f1e706346f9143ec43294e102e2635d71992546d11bf77680c79869ae114f.jpg"/></a>
	Левашовская пустошь. Памятник репрессированным эстонцам.
	<br/><br/>

	<img alt="Левашовская пустошь. Кулигина Лиза, Александрова Ксюша и Варя." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/79b2b8d835474c72ad5fb63f6457a79225276715d848ba84eb8d166f505c42fd.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/8b70d267c92c065ea1daf8f79ad987b2ab9f9ce77b344c0a9c088560190ca91b.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/8b70d267c92c065ea1daf8f79ad987b2ab9f9ce77b344c0a9c088560190ca91b.jpg"/></a>
	Левашовская пустошь. Самые юные участники нашего паломничества: Ксюша, Варя и Лиза.
	<br/><br/>
</div>

<p>Этот же день оказался 9-м со дня упокоения известного петербургского пастыря о. Василия Ермакова. После Левашова мы почтили и его память. Фотографии с посещения могилки отца Василия можно увидеть <a href="/gallery/album-be29a4ec7924ec17">здесь</a>.

</p><p><a href="/gallery">На главную страницу Фотогалереи.</a>


<br/>
<br/>



</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/ed7d4b74f4ab6b83','news/2007/02/rozhd-tchen07.html','2f253ac2511c2c55154d62c88d83a22d14b92601fdafa6cc684e3049b6450102','XV Международные  Рождественские чтения в Москве (28 января - 2 февраля 2007 г.).','<h2>XV Международные  Рождественские чтения в Москве (28 января - 2 февраля 2007 г.).</h2>

<a href="http://pravoslavie.ru/news/070129111813">Открытие чтений</a>.
<br/><br/>
<a href="http://www.pravoslavie.ru/news/070129174759/">Слово Святейшего Патриарха Московского и всея Руси Алексия II на открытии XV Рождественских образовательных чтений</a>.
<br/><br/>
<a href="/lib/read/text-ef38837b729ed3c9">Доклад профессора Московской консерватории, доктора искусствоведения Вячеслава Вячеславовича Медушевского "Музыка и судьба христианской цивилизации" на секции "Православная духовно-музыкальная культура и ее роль в формировании личности"</a>.
<br/><br/>
<a href="/lib/read/text-c11165261c7feeb6">Доклад настоятеля храма Державной иконы Божией Матери свящ. Димитрия Кулигина, подготовленный к круглому столу "Пути православной музыки в XXI в."</a>.
<br/><br/>

<p>Фотографии с XV Международных Рождественских чтений можно посмотреть <a href="/gallery/album-c38d38832caa0581">здесь</a>.

</p><p>Фотографии с XIV Международных Рождественских чтений можно посмотреть <a href="/gallery/album-dc44dc519e906e5c">здесь</a>.




</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/298ed32c39a3e3f4','news/2007/09/sourozh-konf1-progr.html','21055e7ff153192a1f8cdad1cffbc01cce7e86d769a2637f6a478279c3d8770b','1-ая конференция, посвященная осмыслению наследия митрополита Антония Сурожского (28-30 сентября 2007 г.).','<h2>Программа 1-й конференции, посвященной осмыслению наследия митрополита Антония Сурожского (28-30 сентября 2007 г.).</h2>
<br/>
<p>         ПРОГРАММА
<br/><br/>
</p><p>                    28 СЕНТЯБРЯ, ПЯТНИЦА
</p><p>                    БОГОСЛОВИЕ. ПАСТЫРСТВО.
<br/><br/>
</p><p>9.30-10.00 Регистрация
</p><p>10.00 Молитва. Приветственное слово.
<br/><br/>
</p><p>10.30-13.00 Доклады
</p><p>- <a href="/lib/read/text-988821ab4ccf334c">Игумен Петр (Мещеринов). Митрополит Антоний как пример христианской жизни в современных условиях</a>
</p><p>- Протоиерей Стефан Хедли. Митрополит Антоний: проповедь евангельской простоты
</p><p>- А.И. Кырлежев. Митрополит Антоний: контекст жизни и служения
</p><p>- Протоиерей Сергий Овсянников. Быть здесь и сейчас…
<br/><br/>
</p><p>13.00-14.00 Перерыв на обед
</p><p>14.00-17.00 Доклады
</p><p>- А.И. Шмаина-Великанова. Духовное завещание митрополита Антония.
</p><p>  Попытка пересказа несостоявшегося доклада покойного протоиерея Александра Геронимуса
</p><p>- Е.В. Белякова. Канонические основы Устава Сурожской епархии
</p><p>- Д.Ю. Строцев Богословие дружбы
</p><p>- А. Дибо. Наследие митрополита Антония
</p><p>- Дж. Кроу. Христианство в жизни
<br/><br/>
</p><p>17.00-18.30 Круглый стол "Контуры учения митрополита Антония"
</p><p>18.30-19.00 Видеофрагменты бесед митрополита Антония
</p><p>19.00 Молитва
<br/><br/>
</p><p><i>Подробнее с первым днем конференции можно ознакомиться <a href="/archive/90b4c864d2da6fe6">здесь</a>.</i>
<br/><br/>
</p><p>                  29 СЕНТЯБРЯ, СУББОТА
</p><p> ФИЛОСОФИЯ. ПСИХОЛОГИЯ, ПЕДАГОГИКА, ФИЛОЛОГИЯ, МЕДИЦИНА И ДР.
<br/><br/>
</p><p>10.00 Молитва
</p><p>10.15-13.00 Доклады
</p><p>- М.Г. Селезнев. Царство небесное в Евангелии от Матфея. Евангельский текст, народная интерпретация и муки переводчиков. ("Царство Божие - это не место, это состояние". Митрополит Антоний)
</p><p>- А.И. Шмаина-Великанова. Понятие святости у митрополита Антония
</p><p>- И.Я. фон Шлиппе. Место Церкви в секулярном мире
</p><p>- Р. Холдсворт. Христианин и работа
</p><p>- Г.Б. Гутнер Образ Церкви с точки зрения философии общения
<br/><br/>
</p><p>13.00-14.00 Перерыв на обед
</p><p>14.00-17.45
</p><p>- С.М. Панич. "Другой язык" митрополита Антония
</p><p>- А.А. Журавская Проповеди Владыки Антония Сурожского и курс "история религий"
</p><p>- Б.А. Воскресенский. Духовная жизнь и душевная болезнь (из опыта работы психиатра в общине и в больнице)
</p><p>- Ф. де Грааф. Наследие Владыки Антония. Опыт работы с умирающими.
</p><p>- Священник Кристофер Хилл. О хосписе
</p><p>- Ф.Е. Василюк. Категория понимания у митрополита Антония
</p><p>- К.В. Харабет. Проблема борьбы с грехом в контексте предупреждения
</p><p>  девиантного поведения человека в трудах митрополита Сурожского Антония
<br/><br/>
</p><p>18.00 Вечерня
<br/><br/>
</p><p>                30 СЕНТЯБРЯ, ВОСКРЕСЕНЬЕ
</p><p>        ЛИТЕРАТУРА. ИСКУССТВО. ЛИЧНЫЕ СВИДЕТЕЛЬСТВА.
<br/><br/>
</p><p>Литургия
<br/><br/>
</p><p>12.00-13.00 Кофе. Время для свободного общения
</p><p>13.00-14.00 Доклады
</p><p>- А. Пайман. Анализ подхода митрополита Антония к литературному произведению
</p><p>- О.А. Седакова. Язык проповеди, язык проповедника: кризис наших дней и речь Владыки Антония
<br/><br/>
</p><p>14.00-15.00 Круглый стол "Опыт встреч"
</p><p>15.00 - 16.00 Перерыв на обед
</p><p>16.00-17.00 Доклады
</p><p>- Ю.Б. Норштейн. Об искусстве
</p><p>- Архимандрит Виктор (Мамонтов). Пастырь любви
<br/><br/>
</p><p>17.00-18.00 Круглый стол. Подведение итогов
</p><p>18.15 Фильм "Апостол любви" Часть 3-я. Режиссер В.И. Матвеева
</p><p>20.00 Панихида
<br/><br/>


</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/90b4c864d2da6fe6','news/2007/09/sourozh-konf1.html','42084179a7824b13dfba067112c3cc60cc6e0bd0bf8797a661a7db828c2f64a9','1-ая конференция, посвященная осмыслению наследия митрополита Антония Сурожского (28-30 сентября 2007 г.).','<h4>ФОТОГАЛЕРЕЯ</h4>
<br/>
<h2>1-ая конференция, посвященная осмыслению наследия митрополита Антония Сурожского (28-30 сентября 2007 г.).</h2>
<br/>
<p>Прошло уже несколько лет со дня кончины выдающегося пастыря XX века митрополита Сурожского Антония (Блума). Несмотря на то, что Владыка, по сути, ничего не писал, после него остался громадный материал - его беседы, проповеди, его труды по созиданию Церкви Христовой. Для того, чтобы хоть как-то осмыслить все это, нужны годы и годы. Однако с чего-то и когда-то надо начинать. И вот, в конце сентября 2007 г.  Фондом "Духовное наследие митрополита Антония Сурожского" совместно с Библиотекой-Фондом "Русское Зарубежье" была проведена 1-ая конференция, посвященная даже не самому наследию великого архипастыря, а его осмыслению.
</p><p>Коференцию приветствовал кратким словом Святейший Патриарх Московский и всея Руси Алексий II, а также возглавляющий Богословскую комиссию РПЦ Патриарший Экзарх всея Белоруссии, митрополит Минский и Слуцкий Филарет.
</p><p><a href="http://www.metropolit-anthony.orc.ru/conf1.htm">Как впоследствии отметила Елена Львовна Майданович</a>, "как одно из достоинств конференции присутствующие отмечали дух любви и братства, царивший в переполненном зале", а доклады были столь разнообразны и интересны и их было так много, что " на подробное обсуждение недостало времени". "Не было забыто и молитвенное единение: вечерню на второй день (суббота) и заключительную панихиду отслужили на месте, а в воскресенье утром многие собрались на Литургию в одном из ближних храмов, где настоятель, протоиерей Валентин Радугин, давний почитатель Владыки Антония, пригласил к сослужению клириков из числа участников конференции".
</p><p>К конференции была приурочена выставка фотографий и изданий в здании Библиотеки-Фонда "Русское Зарубежье", которая продолжалась до конца октября.
</p><p>Конференция и проходила в здании Библиотеки-Фонда "Русское Зарубежье" на Нижней Радищевской улице и продолжалась трое суток - с 28 по 30 сентября. С ее насыщенной программой можно ознакомиться <a href="http://www.metropolit-anthony.orc.ru/">здесь</a>.
</p><p>Ниже - фоторассказ лишь только о первом дне этой конференции.
<br/><br/>

</p><p>После молитвы и приветственного слова первым из докладчиков выступил <b>игумен Петр (Мещеринов)</b>. Он прочитал замечательный доклад на тему "Митрополит Антоний как пример христианской жизни в современных условиях".
</p><p>Сам текст доклада можно прочитать в нашей "Библиотеке" (он находится <a href="/lib/read/text-988821ab4ccf334c">здесь</a>). Здесь же приведем некоторые мысли из него:
</p><p>Владыка Антоний не был духовником в привычном нам смысле. Он не тащил никого за руку, он показывал пример, как нужно жить. <i>Пастырство</i> владыки Антония основано не на авторитаризме...
</p><p>Что касается <i>эклезиологии</i>. Есть две эклезиологии: по свт. Феофану, человек может непосредственно общаться с Богом; по другой - такого общения быть не может, человек общается только через что-то - идеологию ("Москва - Третий Рим"), традицию и т.п. Владыка Антоний был приверженец 1-ой эклезиологии, настоящей.
</p><p>Свт. Игнатий (Брянчанинов) говорил: какое общество - такая и Церковь. Это и сейчас. Стадность, коммерциализация... - все это проникает в Церковь. Владыка Антоний своей жизнью противостоял подобному.
</p><p>"Позиция частного лица": во главе угла - личное богообщение, а не идеология. Должно быть раскрытие Церкви по отношению к себе, а не страх быть самим собой.
</p><div>
	<img alt="Москва. Библиотека  Фонда «Русское Зарубежье». 1-ая конференция, посвященная осмыслению наследия митрополита Антония Сурожского. Игумен Петр Мещеринов." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/49a70ded102160fe7f6fabf7c7d9527433b658c88d1d41a9bce992f98ae696f7.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/bd051ce07e8ed0f5024264ae020b231f48184ad895e3f0183b41f28c30ebdb20.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/bd051ce07e8ed0f5024264ae020b231f48184ad895e3f0183b41f28c30ebdb20.jpg"/></a>
	Игумен Петр (Мещеринов). Доклад на тему "Митрополит Антоний как пример христианской жизни в современных условиях".
	<br/><br/>
</div>

<p>Следующим докладчиком был англичанин <b>прот. Стефан Хедли</b>, который выступил с докладом на тему "Митрополит Антоний: проповедь евангельской простоты" (по-английски, с переводом на русский язык). Вот некоторые выдержки из этого доклада:
</p><p>Владыка Антоний говорил честно. Своим священником он рекомендовал не увлекаться критикой. Он помогал человеку и - отходил в сторону. Владыка Антоний старался избежать превращения Евангелия в набор клише.
</p><div>
	<img alt="Москва. Библиотека  Фонда «Русское Зарубежье». 1-ая конференция, посвященная осмыслению наследия митрополита Антония Сурожского. Протоиерей Стефан Хедли." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/11e27e163a4e18ffbca80e11e1ecf7480551d79682342b3be0ffb785d8ac9b10.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/83071c06eac7154aeb623114c166ce4752b95f589d810ab43b916b6e07b3f43f.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/83071c06eac7154aeb623114c166ce4752b95f589d810ab43b916b6e07b3f43f.jpg"/></a>
	Протоиерей Стефан Хедли. Доклад на тему "Митрополит Антоний: проповедь евангельской простоты".
	<br/><br/>
</div>

<p>После этого выступления о простоте прозвучал не совсем простой по изложению доклад <b>А.И. Кырлежева</b> на тему: "Митрополит Антоний: контекст жизни и служения". Речь шла о диаспоральности, инкультурации, спиритуализме, керигматическом богословии, экзистенциальном трансцензусе, концептуализации, дихотомии, объективированном мире и других подобных вещах.
</p><div>
	<img alt="Москва. Библиотека  Фонда «Русское Зарубежье». 1-ая конференция, посвященная осмыслению наследия митрополита Антония Сурожского. А.И. Кырлежев." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/069e39d7d3dbd9134d22ad5a7b546ad37f73e38062c7c8fc810fc277187c3ea5.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/a73c230b2f4cccda81cc992b766e42cdc83f57e58f03731ea491397e159b520e.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/a73c230b2f4cccda81cc992b766e42cdc83f57e58f03731ea491397e159b520e.jpg"/></a>
	А.И. Кырлежев. Доклад на тему "Митрополит Антоний: контекст жизни и служения".
	<br/><br/>
</div>

<p>Следующим выступающим был священник из Нидерландов <b>прот. Сергий Овсянников</b> с докладом "Быть здесь и сейчас…". Некоторые мысли этого доклада:
</p><p>Присутствие - "быть при сути". Отцы Церкви говорили о сведении ума в сердце, т.е. о пребывании <i>в настоящем</i>, а мы находимся в прошлом - в сетовании о том, что было, или в будущем - в мечтах.
</p><p><i>Молчание</i> - не как отсутствие слова, а как исихия, безмолвие. Владыка Антоний как-то сказал, что молчание есть изумление. Молчание не есть пассивное состояние. "Аз есмь" - Бог. "Аз есмь" - это пребывание в настоящем.
</p><p>Владыка говорил не "вдвоем", а "втроем": ты, он и - обязательно Христос... Владыка был великим в том смысле, что он не опускался до мелочности, до фрагментарности; он был целостен.
</p><div>
	<img alt="Москва. Библиотека  Фонда «Русское Зарубежье». 1-ая конференция, посвященная осмыслению наследия митрополита Антония Сурожского. Протоиерей Сергий Овсянников." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/4867c51a9b04f3487fad22f1e9701165b0cf91876d0406d863b561d9f79d4f64.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/227df8303c6e787db9a2a3e573c23c8c84bf57340b38a4db15e8c27c581133fa.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/227df8303c6e787db9a2a3e573c23c8c84bf57340b38a4db15e8c27c581133fa.jpg"/></a>
	Протоиерей Сергий Овсянников: "Быть здесь и сейчас...".
	<br/><br/>
</div>

<p>Далее прозвучал доклад <b>Анны Ильиничны Шмаиной-Великановой</b>: "Духовное завещание митрополита Антония".
</p><div>
	<img alt="Москва. Библиотека  Фонда «Русское Зарубежье». 1-ая конференция, посвященная осмыслению наследия митрополита Антония Сурожского. А.И. Шмаина-Великанова." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/56f8e292aeedbe31c2f98cce31d33b84a8bbfa566c65871fc1bb4c312a4a34f8.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/a568b714c7b010f0688fd1df33f173e1c4f78da0493b6e13e7d9e84583a78bc2.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/a568b714c7b010f0688fd1df33f173e1c4f78da0493b6e13e7d9e84583a78bc2.jpg"/></a>
	А.И. Шмаина-Великанова: "Духовное завещание митрополита Антония". По правую руку от нее - Б.А. Воскресенский, по левую - И.Я. фон Шлиппе.
	<br/><br/>
</div>

<p>Затем выступила <b>Елена Владимировна Белякова</b> с интереснейшим докладом "Канонические основы Устава Сурожской епархии". Одной из особенностей устава Сурожской епархии она отметила то, что главным являлся <i>не административный, а евхаристический момент</i>. "Единая евхаристическая община" - таково понимание епархии по этому уставу.
</p><div>
	<img alt="Москва. Библиотека  Фонда «Русское Зарубежье». 1-ая конференция, посвященная осмыслению наследия митрополита Антония Сурожского. Елена Владимировна Белякова." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/4310fa71c3f4e727ed99e305133be98e50b4f8a33cc1f218d96f703408f5f50e.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/e1d1ad0b3eccff08b6802fcadf66066b7ca48b6bbe3a6a129451d055866c6bc3.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/e1d1ad0b3eccff08b6802fcadf66066b7ca48b6bbe3a6a129451d055866c6bc3.jpg"/></a>
	Е.В. Белякова: "Канонические основы Устава Сурожской епархии".
	<br/><br/>
</div>

<p>После доклада "Богословие дружбы" <b>Дмитрия Юрьевича Строцева</b> был зачитан доклад <b>А. Дибо</b> "Наследие митрополита Антония". Ввиду отсутствия автора доклад читала <b>Ирина Яновна фон Шлиппе</b>. Отметим следующие мысли этого доклада:
Примирение для владыки Антония не было компромиссом, он был против какой-либо дискриминации. Когда его спросили о возрождении института диаконисс, он ответил: я - против, если под диакониссой будет подразумеваться служанка. Иерархическую же систему владыка не мыслил иерархией власти: священник, епископ - слуги своей паствы. Он подчеркивал, что мы не можем принадлежать Церкви механически - только действенно, жизненно. <i>А если сегодня наших детей нет в Церкви, то какова цена нашей молитвы?..</i>
</p><p>Затем был зачитан доклад <b>Дж. Кроу</b> "Христианство в жизни" (автор тоже не смогла приехать лично). Некоторые выдержки из него:
"Лучше нарушить правило, чем человека", - говорил владыка своим священникам. Исповедь же надо начинать с того, что спросить себя: чем я обидел Бога? Еще о исповеди: "Вынь голову из помойки и посмотри вверх".
</p><p>Затем состоялся круглый стол на тему «Контуры учения митрополита Антония». Среди выступавших были протодиакон Петр Скорер, В.И. Матвеева, О.А. Седакова.
</p><p><b>Протодиакон Петр Скорер</b> напомнил о том, что владыка требовал от людей полной отдачи и это порой пугало людей. Он также обратил внимание, что существует опасность пользоваться владыкой в своих целях: "он такой", - "нет, он такой". Известный кинорежиссер-документалист, автор многих фильмов о митрополите Антонии Сурожском <b>Валентина Ивановна Матвеева</b> вспоминала о том как однажды владыка, ругая за опоздание на службу, сказал: "Ну, представьте, что апостолы опоздали бы на Тайную Вечерю!", и сказала, что все богословие владыки Антония заключается в возвращении к первообразу - вот это и есть настоящее чудо.
</p><div>
	<img alt="Москва. Библиотека  Фонда «Русское Зарубежье». 1-ая конференция, посвященная осмыслению наследия митрополита Антония Сурожского. " loading="lazy" src="https://media.derzhavnaya.spb.ru/library/123112a32b5129eefa763611097f03c40e81dc8aae1ec292f5fd460fcc6d58aa.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/c21b85430af58f4756fef1bfa7402c03b5a12e55d8d61bd90429e2a4633778e5.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c21b85430af58f4756fef1bfa7402c03b5a12e55d8d61bd90429e2a4633778e5.jpg"/></a>
	Круглый стол. Слева направо: Мелик-Пашаев, В.И. Матвеева, А.И, Шмаина-Великанова, О.А. Седакова, протод. Петр Скорер, прот. Сергий Овсянников.
	<br/><br/>
</div>
<br/><br/>
<p>Программу всех трех дней конференции можно взять <a href="/archive/298ed32c39a3e3f4">здесь</a>.

</p><p>Будем надеяться, что, став первой, эта конференция не будет и последней, а станет ежегодной. Да поможет в этом Бог.
<br/><br/>



</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/d5399689f7215af9','news/2009/03/foto-prestol09-concert.html','04392e8ce829e87b9cb6fdd7b863d3c942ec2bb63c1348fc662daac797bbe976','Храмовый праздник (15 марта 2009 г.) - вечер поэзии, концерт инструментальной музыки, выставка картин.','<h5>ФОТОГАЛЕРЕЯ</h5>
<h2>Храмовый праздник (15 марта 2009 г.): вечер поэзии, концерт инструментальной музыки, выставка картин.</h2>
<p>После праздничного богослужения, <a href="/archive/3ff6a55b0014fa7c">крестного хода</a> и <a href="/archive/3ff6a55b0014fa7c">круглого стола на тему «Проблемы духовно-нравственного воспитания молодежи»</a> состоялся вечер духовной поэзии, праздничный концерт инструментальной музыки, в котором участвовали как учащиеся музыкальных школ, так и студенты и выпукники Санкт-Петербургской консерватории, а затем прошла выставка картин мастерской Вячеслава Чеботаря. Ниже - фотографии с этой творческой части храмового праздника.
<br/><br/>
</p><div>
	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Вечер духовной поэзии. Наталья Бычкова." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/8976e3ae863afd0bfd5ea5d5b4ce1584cd5a5a1cf0f6a9473f9fe4ce0c2ad6fa.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/a92c68ac44496b92e130464d2e60a131634a94a8ac0ae4bbb308a0cc9cfce2e5.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/a92c68ac44496b92e130464d2e60a131634a94a8ac0ae4bbb308a0cc9cfce2e5.jpg"/></a>
	Вечер духовной поэзии. Свои стихи читает православная поэтесса Наталья Бычкова.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Вечер духовной поэзии. Татьяна Поддымова." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/52fbad672dfe48a0628275a87e3d875e361cec0f7abe8c6a22e6a376ab8e849b.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/21db739f79b34d7228b86a0d7ba1789290a9d8ab9309f9bebfcfd61877b93277.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/21db739f79b34d7228b86a0d7ba1789290a9d8ab9309f9bebfcfd61877b93277.jpg"/></a>
	Вечер духовной поэзии. Выступление нашей прихожанки Татьяны Поддымовой.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Сережа и Елена Балина." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/f77192fb1778e30557115196696fdc2a8d7be5089150c59566ba5818f098c060.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/66df4f77a1b871c12b17c9403d6206d1864f064c6ed746eb43a3e10d86580d73.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/66df4f77a1b871c12b17c9403d6206d1864f064c6ed746eb43a3e10d86580d73.jpg"/></a>
	Концерт. Его ведущии: Елена и Сережа Балины.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/e07aa5200bc56f39ef25707caf14e9f2fa932e2507b1c4513ac6a0c158b41d29.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/d0e45cfad861d18fa286bc2280a68686950e4715e6b682fb21497e9402a0195e.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/d0e45cfad861d18fa286bc2280a68686950e4715e6b682fb21497e9402a0195e.jpg"/></a>
	Концерт. Юная домристка.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Валентина Козлова." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/e9ce8026ebaa3296397cae27d7cc25e0b506f1ac7efa1fb176de826cd13f36ca.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/f7ef17915c144d19046dd1d6d8676d4eec7d7e4df6997ed506455aa641dc81c8.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/f7ef17915c144d19046dd1d6d8676d4eec7d7e4df6997ed506455aa641dc81c8.jpg"/></a>
	Концерт. Юная пианистка - Валя Козлова.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Валентина Козлова." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/a124551b63753ae792caba1ba545944aa275e8ce4c111254049bcfbdfadf53f4.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/0864f332e84bf5ea9bfd3fefb40f4671f22324b4c9993dfbe6f6e367ed8d48d0.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/0864f332e84bf5ea9bfd3fefb40f4671f22324b4c9993dfbe6f6e367ed8d48d0.jpg"/></a>
	Концерт. Пианистка постарше - ее сестра Настя Козлова.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Ксения Корчагина." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c09c43b4698e485bc37dda1e316e06050b5d7b49d6ced3981704020c5e556527.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/4dab22515a053aed93eff76f558adf6ec46977e4eec772d9dec6d35425a32efb.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/4dab22515a053aed93eff76f558adf6ec46977e4eec772d9dec6d35425a32efb.jpg"/></a>
	Концерт. Юные аккордеонисты.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Анастасия Корчагина." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/9a07936022d439fbf8831b3c1e3d0a4438a663342f9a821c0e857135cd51a42e.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/eaee1f52c6106fb21350e82129575d38f2c6b572a6685ac9a8785f4b02c186fd.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/eaee1f52c6106fb21350e82129575d38f2c6b572a6685ac9a8785f4b02c186fd.jpg"/></a>
	Концерт. А это - самая юная участница концерта Настя Корчагина (ее сестра выступала в дуэте аккордеонистов).
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/3046a9faba576f3a292dcac434cf02e30f40024b38d5904df87738ad11d2a888.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/6883e1eea440719b5208a1ed8705789582ef8967fa456501876265f1213aee79.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/6883e1eea440719b5208a1ed8705789582ef8967fa456501876265f1213aee79.jpg"/></a>
	Концерт. Еще один юный аккордеонист.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/69ec5251b142c3ec43464a68a438f8f2591a656dc6c945367d65873fac825ba9.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/1ba1f18615dd8c359d64f5bc2f14fae386f47cbe311d5201c0ba42d0aadbc28c.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/1ba1f18615dd8c359d64f5bc2f14fae386f47cbe311d5201c0ba42d0aadbc28c.jpg"/></a>
	Концерт. Аккордеонист постарше.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Елизавета Кулигина." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/5c0c64cac2ca9033b0c4ee8b8fb1d4cdf06c35cb4573cc959614068d93f3494e.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/ed7bf2de92f89e00afb3d99cb450fed8b55944961e01f739e9006c1ea3c4217f.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/ed7bf2de92f89e00afb3d99cb450fed8b55944961e01f739e9006c1ea3c4217f.jpg"/></a>
	Концерт. Главная дарительница цветов участникам концерта. Ждет очередного вручения.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Елена Свитенкова." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/f576287319fec65130a71cb160b5b11dcd0cbc19f997b3a716e5e591cc2ff44b.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/5d22e806ab56f08e88702818c608b3728910a8b564783077443e67ba567b9690.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/5d22e806ab56f08e88702818c608b3728910a8b564783077443e67ba567b9690.jpg"/></a>
	Концерт. За роялем - студентка консерватории Елена Свитенкова.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Марина, тромбон." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/ac752d3cff11067982577af49481a6d9c0850c22bf32fdda4e8a7873bd3b1961.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/acb82fa090896ebe5dfde896cb01ae601d93cef8ae507b2b83e54033c6028c75.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/acb82fa090896ebe5dfde896cb01ae601d93cef8ae507b2b83e54033c6028c75.jpg"/></a>
	Концерт. А эта студентка консерватории - совсем с другим инструментом.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Марина, тромбон, иерей Александр Дягилев, Валентина Васильевна Урбаневич." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/30dce33c9f77bbc6cd7680861edbb6c751443faa351ae100db5d0650a5c07120.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/304d00dffa587d79b9623d503d6441963b26e21fadb2172c301f1938c4e58020.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/304d00dffa587d79b9623d503d6441963b26e21fadb2172c301f1938c4e58020.jpg"/></a>
	Этот инструмент (тромбон - для тех, кто не знает) весьма заинтересовал директора Центра "Гелиос" В.В. Урбаневич и о. Александра Дягилева.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Анастасия и Валентина Козловы, Светлана Козлова (Кулигина)." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/b2773ba7f72b062c0f6f0ebb9dcf3b91f220cdc0335d7fc011e032af312dfc16.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/f02fd12fa050803747e57f6767471ce56252eb5805918b43709ebaa35d526c7a.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/f02fd12fa050803747e57f6767471ce56252eb5805918b43709ebaa35d526c7a.jpg"/></a>
	Пианистки Анастасия и Валентина Козловы после выступлений со своей мамой.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Ксения и Анастасия Корчагины." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/43e5bc99a371a68e6c40454c5dc183a73f01ab51f4f92f8f6b7face7999bceb4.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/44d4af056021858f3455dd3042f5137dc63739e827d619d7b60410eeff4cfb1e.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/44d4af056021858f3455dd3042f5137dc63739e827d619d7b60410eeff4cfb1e.jpg"/></a>
	Аккордеонистки Ксения и Анастасия Корчагины после своих выступлений.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Анастасия и Валентина Козловы, Елена Свитенкова, елена Балина, священник Дмитрий Кулигин, Валентина Васильевна Урбаневич." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/b801470bc953d46bd2b6d66763d87fa22f411662d8cff60c0a238919fda22931.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/8cbe43d99ed35130f6f5ede3b3797cd3a7e7ef33804a17a94ba8e08b20ad86b8.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/8cbe43d99ed35130f6f5ede3b3797cd3a7e7ef33804a17a94ba8e08b20ad86b8.jpg"/></a>
	После концерта с его участниками.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Картина мастерской Вячеслава Чеботаря." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/dd662139cf811499e3ca4979970717b83a770c6a5713308ffa5e0415889e8be5.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/cf623f9afd9ef1c9723aa695f5c835a11754a5d08245d4a95750489b866772c2.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/cf623f9afd9ef1c9723aa695f5c835a11754a5d08245d4a95750489b866772c2.jpg"/></a>
	Картина мастерской Вячеслава Чеботаря.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Картина мастерской Вячеслава Чеботаря." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/98453047ccdb6cc66a8c1b462f29f8d426833f17249010ec7baebd425a98f48f.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/a166daeef21fe6b54432e7a513688c54dbb12b7a9f9b949543ab4e102217c703.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/a166daeef21fe6b54432e7a513688c54dbb12b7a9f9b949543ab4e102217c703.jpg"/></a>
	Картина мастерской Вячеслава Чеботаря.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Трапеза. Елена и Денис Балины." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/e5d7c2f462c01729dcd80e6a5048a6cb038b91780cafe62113d7ba2ef74ee417.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/4fa77ca22e84884b1464329ca1d0fd5a767ba2da14859420087254947dc8a911.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/4fa77ca22e84884b1464329ca1d0fd5a767ba2da14859420087254947dc8a911.jpg"/></a>
	Трапеза после концерта.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Трапеза." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/0beeff8946237a766272776764cfd7c648bbaeb578bcb4347ed48585fee7fa2f.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/23b54c51dde893731b139f95d6b382137bb507eb663e1337851f485ad6801245.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/23b54c51dde893731b139f95d6b382137bb507eb663e1337851f485ad6801245.jpg"/></a>
	Трапеза после концерта.
	<br/><br/>


</div>

<p>Фотографии с крестного хода можно посмотреть <a href="/archive/0a2b35080b7eda60">здесь</a>.
</p><p>Фотографии с круглого стола можно посмотреть <a href="/archive/3ff6a55b0014fa7c">здесь</a>.
</p><p>Аудиозапись репортажа с праздника радиостанции "Град Петров", подготовленного Екатериной Юрьевой, можно прослушать <a href="https://media.derzhavnaya.spb.ru/library/91e18bfc94fa6f6eb0357ba374233c301a19950d04e21fdcfa49c2dbdc8cabc4.mp3">здесь</a><audio controls="" preload="none" src="https://media.derzhavnaya.spb.ru/library/91e18bfc94fa6f6eb0357ba374233c301a19950d04e21fdcfa49c2dbdc8cabc4.mp3"></audio>.

<br/><br/><br/><br/>
</p><p>Фоторепортаж с престольного праздника в 2004 г. можно посмотреть <a href="/gallery/album-3779ee83a8057813">здесь</a>.
<br/>
</p><p>Фоторепортаж с престольного праздника в 2005 г. можно посмотреть <a href="/gallery/album-845a844f739b3f29">здесь</a>.
<br/>
</p><p>Фоторепортаж с престольного праздника в 2006 г. можно посмотреть <a href="/gallery/album-d88a706c1b25aa45">здесь</a>.
<br/>
</p><p> <a href="/gallery">На главную страницу "Фотогалереи"</a>.

<br/>
<br/>


</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/c5b32fe4c0689304','news/2009/03/foto-prestol09-deti.html','208db5167e063529d625b14cc172637ebf15207c10a724e954ba7f5134fe7f2d','Храмовый праздник (15 марта 2009 г.).','<h5>ФОТОГАЛЕРЕЯ</h5>
	<h3>Храм и дети</h3>
<h2>Храмовый праздник (15 марта 2009 г.).</h2>
<br/>
Фотографии детей с престольного праздника, состоявшегося в 2009 году.

<div>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Крестный ход. Дети детского дома." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/b375a7a30236e58d2d1b26685ae9f7a3ed72f71dbf78fbc21e0b0605eb1939f1.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/5aedca08c611a5d754fbb3e2393460e590313c5070c62a78079ab467ebbfaa81.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/5aedca08c611a5d754fbb3e2393460e590313c5070c62a78079ab467ebbfaa81.jpg"/></a>
	Крестный ход. Наши дети.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи»." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/9fb331aa4b5d252d2000bc15d409e01fe72c6f66e6fc44ad29b113ff998f0e0d.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/d124218d45f97f4a92d35e87df30c645edca4f97b49f87287d5a93c3d81fafc7.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/d124218d45f97f4a92d35e87df30c645edca4f97b49f87287d5a93c3d81fafc7.jpg"/></a>
	Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». Один из воспитанников детского дома. Наверное, делает зарисовки с натуры...
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/e07aa5200bc56f39ef25707caf14e9f2fa932e2507b1c4513ac6a0c158b41d29.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/d0e45cfad861d18fa286bc2280a68686950e4715e6b682fb21497e9402a0195e.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/d0e45cfad861d18fa286bc2280a68686950e4715e6b682fb21497e9402a0195e.jpg"/></a>
	Концерт. Юная домристка.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Валентина Козлова." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/e9ce8026ebaa3296397cae27d7cc25e0b506f1ac7efa1fb176de826cd13f36ca.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/f7ef17915c144d19046dd1d6d8676d4eec7d7e4df6997ed506455aa641dc81c8.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/f7ef17915c144d19046dd1d6d8676d4eec7d7e4df6997ed506455aa641dc81c8.jpg"/></a>
	Концерт. Юная пианистка - Валя Козлова.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Валентина Козлова." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/a124551b63753ae792caba1ba545944aa275e8ce4c111254049bcfbdfadf53f4.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/0864f332e84bf5ea9bfd3fefb40f4671f22324b4c9993dfbe6f6e367ed8d48d0.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/0864f332e84bf5ea9bfd3fefb40f4671f22324b4c9993dfbe6f6e367ed8d48d0.jpg"/></a>
	Концерт. Пианистка постарше - ее сестра Настя Козлова.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Ксения Корчагина." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c09c43b4698e485bc37dda1e316e06050b5d7b49d6ced3981704020c5e556527.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/4dab22515a053aed93eff76f558adf6ec46977e4eec772d9dec6d35425a32efb.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/4dab22515a053aed93eff76f558adf6ec46977e4eec772d9dec6d35425a32efb.jpg"/></a>
	Концерт. Юные аккордеонисты.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Анастасия Корчагина." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/9a07936022d439fbf8831b3c1e3d0a4438a663342f9a821c0e857135cd51a42e.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/eaee1f52c6106fb21350e82129575d38f2c6b572a6685ac9a8785f4b02c186fd.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/eaee1f52c6106fb21350e82129575d38f2c6b572a6685ac9a8785f4b02c186fd.jpg"/></a>
	Концерт. А это - самая юная участница концерта Настя Корчагина (ее сестра выступала в дуэте аккордеонистов).
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/3046a9faba576f3a292dcac434cf02e30f40024b38d5904df87738ad11d2a888.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/6883e1eea440719b5208a1ed8705789582ef8967fa456501876265f1213aee79.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/6883e1eea440719b5208a1ed8705789582ef8967fa456501876265f1213aee79.jpg"/></a>
	Концерт. Еще один юный аккордеонист.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/69ec5251b142c3ec43464a68a438f8f2591a656dc6c945367d65873fac825ba9.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/1ba1f18615dd8c359d64f5bc2f14fae386f47cbe311d5201c0ba42d0aadbc28c.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/1ba1f18615dd8c359d64f5bc2f14fae386f47cbe311d5201c0ba42d0aadbc28c.jpg"/></a>
	Концерт. Аккордеонист постарше.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Елизавета Кулигина." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/5c0c64cac2ca9033b0c4ee8b8fb1d4cdf06c35cb4573cc959614068d93f3494e.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/ed7bf2de92f89e00afb3d99cb450fed8b55944961e01f739e9006c1ea3c4217f.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/ed7bf2de92f89e00afb3d99cb450fed8b55944961e01f739e9006c1ea3c4217f.jpg"/></a>
	Концерт. Главная дарительница цветов участникам концерта. Ждет очередного вручения.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Анастасия и Валентина Козловы, Светлана Козлова (Кулигина)." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/b2773ba7f72b062c0f6f0ebb9dcf3b91f220cdc0335d7fc011e032af312dfc16.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/f02fd12fa050803747e57f6767471ce56252eb5805918b43709ebaa35d526c7a.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/f02fd12fa050803747e57f6767471ce56252eb5805918b43709ebaa35d526c7a.jpg"/></a>
	Пианистки Анастасия и Валентина Козловы после выступлений со своей мамой.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Концерт. Ксения и Анастасия Корчагины." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/43e5bc99a371a68e6c40454c5dc183a73f01ab51f4f92f8f6b7face7999bceb4.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/44d4af056021858f3455dd3042f5137dc63739e827d619d7b60410eeff4cfb1e.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/44d4af056021858f3455dd3042f5137dc63739e827d619d7b60410eeff4cfb1e.jpg"/></a>
	Аккордеонистки Ксения и Анастасия Корчагины после своих выступлений.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Детский дом " loading="lazy" src="https://media.derzhavnaya.spb.ru/library/2a561641d632f6ef1d817534a1815c626e5e86ec6c65997ba148c72eea0d885a.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/5082e9fd97057d4e1a5cb6112279283030debf935e190a5b90044db7b49eae60.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/5082e9fd97057d4e1a5cb6112279283030debf935e190a5b90044db7b49eae60.jpg"/></a>
	И опять наши дети.
	<br/><br/>

</div>

<p>Больше фотографий с крестного хода можно посмотреть <a href="/archive/0a2b35080b7eda60">здесь</a>.
</p><p>Больше фотографий с круглого стола можно посмотреть <a href="/archive/3ff6a55b0014fa7c">здесь</a>.
</p><p>Больше фотографий с концерта можно посмотреть <a href="/archive/d5399689f7215af9">здесь</a>.
</p><p>Аудиозапись репортажа с праздника радиостанции "Град Петров", подготовленного Екатериной Юрьевой, можно прослушать <a href="https://media.derzhavnaya.spb.ru/library/91e18bfc94fa6f6eb0357ba374233c301a19950d04e21fdcfa49c2dbdc8cabc4.mp3">здесь</a><audio controls="" preload="none" src="https://media.derzhavnaya.spb.ru/library/91e18bfc94fa6f6eb0357ba374233c301a19950d04e21fdcfa49c2dbdc8cabc4.mp3"></audio>.
<br/>
</p><p> <a href="/gallery">На главную страницу "Фотогалереи"</a>.


<br/>
<br/>


</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/3ff6a55b0014fa7c','news/2009/03/foto-prestol09-table.html','ded777cf66aee6dd2d46c48dee241af5486ef2fac13b1476857198dcd4ac608b','Храмовый праздник (15 марта 2009 г.) - круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи».','<h5>ФОТОГАЛЕРЕЯ</h5>
<h2>Храмовый праздник (15 марта 2009 г.): круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи».</h2>
<br/>
<p>В этом году праздник получился как никогда многочисленный и насыщенный. После праздничного богослужения, <a href="/archive/0a2b35080b7eda60">крестного хода</a> и подкрепления телесных сил состоялся организованный нашим храмом и детским центором "Гелиос" круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи».
</p><p>В круглом столе участвовали:
</p><p> - настоятель храма священник Димитрий Кулигин,
</p><p> - директор Центра "Гелиос" Валентина Васильевна Урбаневич,
</p><p> - настоятель церкви в с. Загубье и клирик Богоявленского храма на Гутуевском острове священник Александр Дягилев,
</p><p> - советник председателя Совета Федерации Наталия Леонидовна Евдокимова,
</p><p> - помошник депутата Государственной Думы В. Войтановского Олег Петрович Мироненко,
</p><p> - президент Фонда "Сверхкартина Вячеслава Чеботаря" художник Вячеслав Павлович Чеботарь.
<br/>
</p><p>Ниже представлены фотографии с этого круглого стола.

</p><div>
	<img alt="Храмовый праздник Державной иконы Божией Матери. Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». Наталья Леонидовна Евдокимова, священник Димитрий Кулигин, священник Александр Дягилев, художник Вячеслав Чеботарь, Олег Петрович Мироненко." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/b84adb229cf307808d2a9bfcb5617496e6b796c737f9eded144eb67e7b380e21.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/378a98406c81fa3724e8b94154db41c354dd113731a77c99652bad338ebd9a26.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/378a98406c81fa3724e8b94154db41c354dd113731a77c99652bad338ebd9a26.jpg"/></a>
	Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». Его участники (слева направо): художник Вячеслав Чеботарь, политик Н.Л. Евдокимова, директор детского дома "Гелиос" В.В. Урбаневич, настоятель нашего храма свящ. Димитрий Кулигин, свящ. Александр Дягилев, политик О.П. Мироненко.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». Екатерина Юрьева, Град Петров." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/b643f0dc1f15f987f33e5675733c422686fcc74d3b4e3d75efac980da81b1f60.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/e9e155e6393553787ee9cec44e5c1c4974af6c19c1dc00bb5f0ffc089567cfb6.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/e9e155e6393553787ee9cec44e5c1c4974af6c19c1dc00bb5f0ffc089567cfb6.jpg"/></a>
	Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». К нему готовится корреспондент радиостанции "Град Петров" Екатерина Юрьева.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи»." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/3ba2e562ca541b61b16a6e028ed1450bfd8f7f5540486259450e3891ab1fd6b6.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/b7dc7b0fd2d2d8e1d0cfa706795356f98bfffc271ce896051704491b8e76b887.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/b7dc7b0fd2d2d8e1d0cfa706795356f98bfffc271ce896051704491b8e76b887.jpg"/></a>
	Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». О детском центре "Гелиос" рассказывает его сотрудник Михаил Юрьевич.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». Наталья Леонидовна Евдокимова, священник Димитрий Кулигин, священник Александр Дягилев, художник Вячеслав Чеботарь." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/dcaaf34e376b54e303a384fa49d4f23263ce979fc9d58c1b8f64435c5d6ef225.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/6953b399570421a7011a3d4563c8d9b2cb2680dbceead0d2f40a2cb13aba6db2.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/6953b399570421a7011a3d4563c8d9b2cb2680dbceead0d2f40a2cb13aba6db2.jpg"/></a>
	Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». Выступление советника председателя Совета Федерации Натальи Леонидовны Евдокимовой.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». Наталья Леонидовна Евдокимова, священник Димитрий Кулигин, священник Александр Дягилев, художник Вячеслав Чеботарь, Олег Петрович Мироненко." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/445458cfdcbc81ff9c7a3550b9026a66d9a56c8d98108817785926f1991e3d56.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/af9b348db3ad8de331f23eb6177449d588279fe3dde4c8a64525560f880f9ab5.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/af9b348db3ad8de331f23eb6177449d588279fe3dde4c8a64525560f880f9ab5.jpg"/></a>
	Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». Дискуссия между о. Димитрием Кулигиным и Н. Л. Евдокимовой по поводу основ православной веры.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи»." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/9fb331aa4b5d252d2000bc15d409e01fe72c6f66e6fc44ad29b113ff998f0e0d.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/d124218d45f97f4a92d35e87df30c645edca4f97b49f87287d5a93c3d81fafc7.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/d124218d45f97f4a92d35e87df30c645edca4f97b49f87287d5a93c3d81fafc7.jpg"/></a>
	Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». Один из воспитанников детского дома. Наверное, делает зарисовки с натуры...
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». Олег Петрович Мироненко" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/2d97d0cd29d6fc58e09bbac18824ef12bbec5fb9e78f176d901e2242aea6e4d2.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/c723a8ff865d31f1f3fd874d631fb441f21cd2142ca75f084ee6bef4c26ff689.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c723a8ff865d31f1f3fd874d631fb441f21cd2142ca75f084ee6bef4c26ff689.jpg"/></a>
	Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». Выступление Олега Петровича Мироненко.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи»." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/0254b8a6b94320eeec93dabbec2f9f13f818afddd7b60e30b5a3724a42a12544.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/cce3881bbd97d7a5d3f8a452e16cec9815dc119c39f87d66592ca7fb6966d62f.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/cce3881bbd97d7a5d3f8a452e16cec9815dc119c39f87d66592ca7fb6966d62f.jpg"/></a>
	Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». Выступление из зала.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». Оперативный пресс-центр." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/582d612c2c77fde2689bb7a2809f9b17eddc0e4331a234923399d68222cae744.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/b92a9f57e29b0cf535782b61d3671333fbca37f36a590712c5c37ef62ec66f27.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/b92a9f57e29b0cf535782b61d3671333fbca37f36a590712c5c37ef62ec66f27.jpg"/></a>
	Круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». Оперативный пресс-центр: на этом стенде размещалась информация во время дискуссии.
	<br/><br/>
</div>

<p>После круглого стола состоялся праздничный концерт, на котором читались стихи и звучала музыка на самых разных музыкальных инструментах. Фотографии с праздничного концерта находятся на <a href="/archive/d5399689f7215af9">этой страничке</a>. После концерта был просмотр выставки картин учеников Вячеслава Чеботаря.
<br/><br/>
</p><p>Фотографии с крестного хода можно посмотреть <a href="/archive/0a2b35080b7eda60">здесь</a>.

</p><p>Аудиозапись репортажа с праздника радиостанции "Град Петров", подготовленного Екатериной Юрьевой, можно прослушать <a href="https://media.derzhavnaya.spb.ru/library/91e18bfc94fa6f6eb0357ba374233c301a19950d04e21fdcfa49c2dbdc8cabc4.mp3">здесь</a><audio controls="" preload="none" src="https://media.derzhavnaya.spb.ru/library/91e18bfc94fa6f6eb0357ba374233c301a19950d04e21fdcfa49c2dbdc8cabc4.mp3"></audio>.

<br/><br/><br/><br/>
</p><p>Фоторепортаж с престольного праздника в 2004 г. можно посмотреть <a href="/gallery/album-3779ee83a8057813">здесь</a>.
<br/>
</p><p>Фоторепортаж с престольного праздника в 2005 г. можно посмотреть <a href="/gallery/album-845a844f739b3f29">здесь</a>.
<br/>
</p><p>Фоторепортаж с престольного праздника в 2006 г. можно посмотреть <a href="/gallery/album-d88a706c1b25aa45">здесь</a>.
<br/>
</p><p> <a href="/gallery">На главную страницу "Фотогалереи"</a>.

<br/>
<br/>


</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/0a2b35080b7eda60','news/2009/03/foto-prestol09.html','168b0f1829f3c734e47bf1450acec4b904a8e9cf2d43d323ac4b0ad9171c3f28','Храмовый праздник (15 марта 2009 г.).','<h5>ФОТОГАЛЕРЕЯ</h5>
<h2>Храмовый праздник (15 марта 2009 г.).</h2>
<br/>
В этом году праздник получился как никогда многочисленный и насыщенный. Пришло много гостей, был корреспондент с радиостанции "Град Петров", представители СПбДАиС, состоялся <a href="/archive/3ff6a55b0014fa7c">круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи»</a>, в котором приняли участие священники, политики, представители творческой интеллигенции, <a href="/archive/d5399689f7215af9">прошел праздничный концерт</a>.
<div>
	<img alt="Храмовый праздник Державной иконы Божией Матери. Крестный ход." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/eb8b29218c5106ba9aa75b18019e9edf9c35bd685724a0be085450f3da6ddb5a.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/f4be75f0068ea9d1ece68e8ca2eb41a6f85e1531edc5c369d93a1be15d3b6d45.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/f4be75f0068ea9d1ece68e8ca2eb41a6f85e1531edc5c369d93a1be15d3b6d45.jpg"/></a>
	Подготовка крестного хода.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Крестный ход. Валентина Васильевна Урбаневич." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/0332c3716938195fafa0545dc0b2efb3ad8b475e228c4b481032eae7508b9c94.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/11ca071b1b4fc17720d20d526527b70c29e6b19568c4dca49cb3f585b3d09017.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/11ca071b1b4fc17720d20d526527b70c29e6b19568c4dca49cb3f585b3d09017.jpg"/></a>
	Крестный ход. Директор Центра "Гелиос" В.В. Урбаневич с иконой своей небесной покровительницы - мц. Валентины.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Крестный ход. Михаил Клименко, роман Кузьмин, Ирина Матюнина (Клименко), Дмитрий Игнатьев." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/fa7dc196a65147d70076f3d1f2379a24fc22e340acdae716ac5b928250e0f294.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/61eb8f2c487814ee054feb8850019d7885283b63c78cef5bc77d0b2872f4d93a.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/61eb8f2c487814ee054feb8850019d7885283b63c78cef5bc77d0b2872f4d93a.jpg"/></a>
	Крестный ход. Пресса на изготовке.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Крестный ход. Денис Балин." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/6b4ebf841f94bb11e99ebd9a927fb638e1f97e585bda17dbe79a67cdf2146fcb.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/f56e6cfa0207300d44a31a583c9736e777b0ca332e40a0726a39f4bee72ac785.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/f56e6cfa0207300d44a31a583c9736e777b0ca332e40a0726a39f4bee72ac785.jpg"/></a>
	Крестный ход. Храмовый образ.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Крестный ход. Колокол. Галинна Иконникова." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/65f9e6f88bdc356ddee18add1c9e34e64d6441dd35dd1946a953363b055bc905.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/076f77f49359996246597e36709402b43a19ba4a7c047798ec616a79e0e28aa4.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/076f77f49359996246597e36709402b43a19ba4a7c047798ec616a79e0e28aa4.jpg"/></a>
	Крестный ход. Главный возвещатель праздника - наша прихожанка Галина Иконникова.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Крестный ход. священник Димитрий Кулигин." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/7ee822c22e694754d71620907f19a6b541776b551476ef62e80c5fd7aab880e0.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/c39237b20216d3817b4e3ea5671259a9e0aacf36e4d3ee54a61a12d500504189.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/c39237b20216d3817b4e3ea5671259a9e0aacf36e4d3ee54a61a12d500504189.jpg"/></a>
	Крестный ход. 1-ая остановка. Благословение настоятеля храма свящ. Димитрия Кулигина.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Крестный ход. свящ. Александр Дягилев." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/83d23f14a5bb115f13b44bcca2b19b453295c94805eb4f3e6d3e3a539d9ff35d.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/e7e19dd557da6152520ce29fe7e21b991e996d6ae5417f129f668a2d124fb74b.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/e7e19dd557da6152520ce29fe7e21b991e996d6ae5417f129f668a2d124fb74b.jpg"/></a>
	Крестный ход. Участник праздника - священник Александр Дягилев.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Крестный ход. священник Дмитрий Кулигин, Александр Дягилев, Денис Балин, Сергей Александров." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/7b944e78af4d74de4d560876673077504c0fc6634bef12e034ea06a36fb7ab5a.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/7e7ac576a3f2459042c571f27bf674a27a2089217ece2de991caf8e39ef6f780.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/7e7ac576a3f2459042c571f27bf674a27a2089217ece2de991caf8e39ef6f780.jpg"/></a>
	Крестный ход. Чтение Евангелия.
	<br/><br/>

	<img alt="Храмовый праздник Державной иконы Божией Матери. Крестный ход. Дети детского дома." loading="lazy" src="https://media.derzhavnaya.spb.ru/library/b375a7a30236e58d2d1b26685ae9f7a3ed72f71dbf78fbc21e0b0605eb1939f1.jpg"/><br/>
	<a data-gallery-photo="" href="https://media.derzhavnaya.spb.ru/library/5aedca08c611a5d754fbb3e2393460e590313c5070c62a78079ab467ebbfaa81.jpg"><img alt="Просмотреть большое изображение в новом окне" loading="lazy" src="https://media.derzhavnaya.spb.ru/library/5aedca08c611a5d754fbb3e2393460e590313c5070c62a78079ab467ebbfaa81.jpg"/></a>
	Крестный ход. Наши дети.
	<br/><br/>

</div>

<p>После праздничного богослужения и подкрепления телесных сил состоялся круглый стол на тему «Проблемы духовно-нравственного воспитания молодежи». Фотографии с него можно посмотреть <a href="/archive/3ff6a55b0014fa7c">здесь</a>.
</p><p>А вечером прошел праздничный концерт. Фотографии с него находятся на <a href="/archive/d5399689f7215af9">этой страничке</a>.
</p><p>Аудиозапись репортажа с праздника радиостанции "Град Петров", подготовленного Екатериной Юрьевой, можно прослушать <a href="https://media.derzhavnaya.spb.ru/library/91e18bfc94fa6f6eb0357ba374233c301a19950d04e21fdcfa49c2dbdc8cabc4.mp3">здесь</a><audio controls="" preload="none" src="https://media.derzhavnaya.spb.ru/library/91e18bfc94fa6f6eb0357ba374233c301a19950d04e21fdcfa49c2dbdc8cabc4.mp3"></audio>.

<br/><br/><br/><br/>
</p><p>Фоторепортаж с престольного праздника в 2004 г. можно посмотреть <a href="/gallery/album-3779ee83a8057813">здесь</a>.
<br/>
</p><p>Фоторепортаж с престольного праздника в 2005 г. можно посмотреть <a href="/gallery/album-845a844f739b3f29">здесь</a>.
<br/>
</p><p>Фоторепортаж с престольного праздника в 2006 г. можно посмотреть <a href="/gallery/album-d88a706c1b25aa45">здесь</a>.
<br/>
</p><p> <a href="/gallery">На главную страницу "Фотогалереи"</a>.


<br/>
<br/>


</p>','ru');
INSERT INTO web.archive_page(path,source_path,source_sha256,title,body,locale) VALUES('/archive/ce761d7c8fd4049c','news/2010/gatchina241010.html','525b0f953cc483c92f93dac0c54f40e51ca435fec3686bdf2d5582e938cc35ec','Паломничество к Гатчинским святыням (24 октября 2010 г.).','<h2>Наши паломничества</h2><h2>
		</h2><h2>Крестный ход в честь дня перенесения Гатчинских святынь - частицы древа Креста Господня, Филермской иконы Божией Матери и десницы св. Иоанна Предтечи (24 октября 2009 г.).</h2>
<br/>
Ниже даны ссылки на видеофрагменты о крестном ходе из Гатчинского дворца в Павловский собор в октябре 2009 г.:
<p><a href="https://media.derzhavnaya.spb.ru/library/bad6c8ff8e5429d20ed5f26eed94efe5e63146d9df2530ccf1d5b76df3b1b442.mp4">видео 1</a><video controls="" preload="none" src="https://media.derzhavnaya.spb.ru/library/bad6c8ff8e5429d20ed5f26eed94efe5e63146d9df2530ccf1d5b76df3b1b442.mp4"></video>
</p><p><a href="https://media.derzhavnaya.spb.ru/library/009e0e1f978621fbde821f0aeb5c0e9ed934f4a5c646f79e3f36e852f30eb784.mp4">видео 2</a><video controls="" preload="none" src="https://media.derzhavnaya.spb.ru/library/009e0e1f978621fbde821f0aeb5c0e9ed934f4a5c646f79e3f36e852f30eb784.mp4"></video>
</p><p><a href="https://media.derzhavnaya.spb.ru/library/15bf5b6459923a0a73765d52891de79e4a2233f23b1af04b729e7cb819295788.mp4">видео 3</a><video controls="" preload="none" src="https://media.derzhavnaya.spb.ru/library/15bf5b6459923a0a73765d52891de79e4a2233f23b1af04b729e7cb819295788.mp4"></video>
</p><p><a href="https://media.derzhavnaya.spb.ru/library/0cb3c6e56785c4b0bc25964501bc8fec63e2b122b71a3770a1c72496f3ef03ac.mp4">видео 4</a><video controls="" preload="none" src="https://media.derzhavnaya.spb.ru/library/0cb3c6e56785c4b0bc25964501bc8fec63e2b122b71a3770a1c72496f3ef03ac.mp4"></video>
</p><p><a href="https://media.derzhavnaya.spb.ru/library/1e877396cbebc4fd20ab845215c683f5c0b625300e8af58e2757b35896d43545.mp4">видео 5</a><video controls="" preload="none" src="https://media.derzhavnaya.spb.ru/library/1e877396cbebc4fd20ab845215c683f5c0b625300e8af58e2757b35896d43545.mp4"></video>
</p><p><a href="https://media.derzhavnaya.spb.ru/library/7d7bd5ee264eb6a9b0d199f0989eab37f21d57c7514255e19cf0e859794155b0.mp4">видео 6</a><video controls="" preload="none" src="https://media.derzhavnaya.spb.ru/library/7d7bd5ee264eb6a9b0d199f0989eab37f21d57c7514255e19cf0e859794155b0.mp4"></video>
<br/><br/>
</p><p>Историю гатчинских святынь можно прочитать <a href="/lib/read/text-61d83323ceabcc01">здесь</a>.
</p><p> Фотографии с поездки в Гатчину в 2003 г. можно посмотреть <a href="/gallery/album-d4ad8a86328e13d6">здесь</a>.
</p><p>Фотографии с Божественной Литургии и молебна в храмовый праздник - день памяти свв. первоверховных апп. Петра и Павла, - когда здесь пребывала десница св. Иоанна Предтечи, можно посмотреть <a href="/gallery/album-dd6ee9ef7837dcad">здесь</a>
</p><p>Фотографии с торжества по случаю перенесения гатчинских святынь 24 октября 2005 г. можно посмотреть <a href="/gallery/album-736bac084e0843ba">здесь</a>.
</p><p>Фотографии с торжества по случаю перенесения гатчинских святынь 24 октября 2006 г. можно посмотреть <a href="/gallery/album-6915f4a831b4f511">здесь</a>.
</p><p>Фотографии с торжества по случаю перенесения гатчинских святынь 24 октября 2009 г. можно посмотреть <a href="/gallery/album-87634ae381cb07c8">здесь</a>.

<br/>
<br/>


</p>','ru');
CREATE TABLE web.archive_recording (source_path text PRIMARY KEY, url text NOT NULL, video boolean NOT NULL);
INSERT INTO web.archive_recording(source_path,url,video) VALUES('audio/hram_prazdnik-09-grad_petrov.mp3','https://media.derzhavnaya.spb.ru/library/91e18bfc94fa6f6eb0357ba374233c301a19950d04e21fdcfa49c2dbdc8cabc4.mp3',false);
INSERT INTO web.archive_recording(source_path,url,video) VALUES('video/gatchina2010-1.mp4','https://media.derzhavnaya.spb.ru/library/bad6c8ff8e5429d20ed5f26eed94efe5e63146d9df2530ccf1d5b76df3b1b442.mp4',true);
INSERT INTO web.archive_recording(source_path,url,video) VALUES('video/gatchina2010-2.mp4','https://media.derzhavnaya.spb.ru/library/009e0e1f978621fbde821f0aeb5c0e9ed934f4a5c646f79e3f36e852f30eb784.mp4',true);
INSERT INTO web.archive_recording(source_path,url,video) VALUES('video/gatchina2010-3.mp4','https://media.derzhavnaya.spb.ru/library/15bf5b6459923a0a73765d52891de79e4a2233f23b1af04b729e7cb819295788.mp4',true);
INSERT INTO web.archive_recording(source_path,url,video) VALUES('video/gatchina2010-4.mp4','https://media.derzhavnaya.spb.ru/library/0cb3c6e56785c4b0bc25964501bc8fec63e2b122b71a3770a1c72496f3ef03ac.mp4',true);
INSERT INTO web.archive_recording(source_path,url,video) VALUES('video/gatchina2010-5.mp4','https://media.derzhavnaya.spb.ru/library/1e877396cbebc4fd20ab845215c683f5c0b625300e8af58e2757b35896d43545.mp4',true);
INSERT INTO web.archive_recording(source_path,url,video) VALUES('video/gatchina2010-6.mp4','https://media.derzhavnaya.spb.ru/library/7d7bd5ee264eb6a9b0d199f0989eab37f21d57c7514255e19cf0e859794155b0.mp4',true);
INSERT INTO web.archive_recording(source_path,url,video) VALUES('audio/dim_kuligin2010-03-12.mp3','https://media.derzhavnaya.spb.ru/library/7600c433b582c295475cc72cbd480dcd62ab05901bd8d136cb822785342f0268.mp3',false);
INSERT INTO web.archive_recording(source_path,url,video) VALUES('audio/Filaret.mp3','https://media.derzhavnaya.spb.ru/library/7fa83d66e9fa5a6eeafa552fa9eaaf9eb74164d5890405bcdb33e463d5e9d2e4.mp3',false);
INSERT INTO web.translation(key,lang,value) VALUES('archive.title','ru','Архив и полезные ссылки') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('archive.title','en','Archive and useful links') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('archive.title','fr','Archives et liens utiles') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('archive.notice','ru','Историческая публикация. Сведения и внешние ссылки сохранены по старому сайту; они могут быть неактуальны.') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('archive.notice','en','Historical publication. Information and external links are preserved from the old website and may be out of date.') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('archive.notice','fr','Publication historique. Les informations et les liens externes proviennent de l’ancien site et peuvent être obsolètes.') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('archive.original','ru','Материал показан на языке оригинала.') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('archive.original','en','This material is shown in its original language.') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('archive.original','fr','Ce contenu est présenté dans sa langue d’origine.') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('search.title','ru','Поиск по сайту') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('search.title','en','Search the site') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('search.title','fr','Rechercher sur le site') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('search.submit','ru','Найти') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('search.submit','en','Search') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('search.submit','fr','Rechercher') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('search.library','ru','Поиск по библиотеке') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('search.library','en','Search the library') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('search.library','fr','Rechercher dans la bibliothèque') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('search.web','ru','Поиск по всему сайту в Google') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('search.web','en','Search the whole site with Google') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('search.web','fr','Rechercher sur tout le site avec Google') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('archive.recordings','ru','Аудио и видео из архива') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('archive.recordings','en','Archive audio and video') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
INSERT INTO web.translation(key,lang,value) VALUES('archive.recordings','fr','Archives audio et vidéo') ON CONFLICT(key,lang) DO UPDATE SET value=EXCLUDED.value;
-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE web.archive_recording;
DROP TABLE web.archive_page;
DELETE FROM web.translation WHERE key IN ('archive.title','archive.notice','archive.original','search.title','search.submit','search.library','search.web','archive.recordings');
-- +goose StatementEnd
