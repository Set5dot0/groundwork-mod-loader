"""Formed hardware and wear surfaces on the quarry hopper, in glTF vehicle space."""
import math
import numpy as np


def _normal(a, b, c, outside):
    n = np.cross(np.subtract(b, a), np.subtract(c, a))
    n /= np.linalg.norm(n)
    return -n if np.dot(n, outside) < 0 else n


def _weld(g, a, b, radius=.008):
    # Short skip welds have a lead-in and run-out rather than a square bar end.
    a, b = np.asarray(a), np.asarray(b)
    g.cylinder(a, b, radius, 'Galvanized gunmetal', 7)


def _liner_panels(g, rings):
    # The rectangular end slopes see the most sliding wear. The sheets are
    # staggered by row so adjoining corners never create a four-way catch point.
    for front in (False, True):
        iz = 3 if front else 2
        for row in (0, 1):
            a, b = rings[row], rings[row + 1]
            def point(u, t):
                half = a[0] + t * (b[0] - a[0])
                return np.array((u * half, a[1] + t*(b[1]-a[1]), a[iz] + t*(b[iz]-a[iz])))
            normal = _normal(point(-1,0), point(1,0), point(1,1), (0,1,0))
            edges = (-.989,-.315,.315,.989) if row else (-.989,-.55,.12,.65,.989)
            for ii, (left, right) in enumerate(zip(edges, edges[1:])):
                u0,u1=left+.0025,right-.0025
                t0,t1=(.052,.994) if row==0 else (.004,.981)
                offset = normal * (.005 + .0015*((ii+row)%2))
                # True surfaces, incl. the plate's visible step at the shingled joint.
                points = [point(u0,t0)+offset,point(u1,t0)+offset,point(u1,t1)+offset,point(u0,t1)+offset]
                g.face(points,'Brushed liner',normal)
                g.face([points[0]-offset,points[1]-offset,points[1],points[0]],
                       'Galvanized gunmetal',-normal+.2*np.array((0,-1,0)))
                for t in (t0+.035, t1-.028):
                    for u in (u0+.036, u1-.036):
                        base = point(u,t)+offset
                        g.cylinder(base, base+normal*.003, .018,'Galvanized gunmetal', 8)
                        g.cylinder(base+normal*.003, base+normal*.004, .009,'Zinc hardware', 4)


def _end_gusset(g, side, z, flip):
    # Perimeter angle with a cropped toe to keep the gusset out of the walkway.
    poly=np.array([[side*1.196,2.241,z-.048*flip],
                   [side*1.196,2.241,z+.301*flip],
                   [side*1.152,1.826,z+.062*flip],
                   [side*1.152,1.826,z-.048*flip]])
    normal=_normal(*poly[:3],(side,0,0))
    g.face(poly,'Folded rib enamel',normal)
    raised = normal*.011
    g.face(poly+raised,'Folded rib enamel',normal)
    for j in range(4):
        k=(j+1)%4
        g.face([poly[j],poly[k],poly[k]+raised,poly[j]+raised],'Knuckle rail')
    for y,dz in ((2.183,.018),(2.182,.188),(1.928,.016)):
        x=side*(1.152+(y-1.826)*(.044/.415)) + raised[0]
        g.bolt((x,y,z+flip*dz),normal,.023)


def _cleanout(g, side, mid):
    slope=(.92-.52)/(.90)
    y0=1.475
    norm=np.array((side,-slope,0))
    norm/=np.linalg.norm(norm)
    def p(z,y,depth):
        x=.555+(y-.80)*slope
        return np.array((side*x,y,mid+z))+norm*depth
    def plate(w,h,r,offset,mat):
        pts=[(-w+r,-h), (w-r,-h), (w,-h+r), (w,h-r),
             (w-r,h),(-w+r,h),(-w,h-r),(-w,-h+r)]
        g.face([p(z,y0+y,offset) for z,y in pts],mat,norm)
    plate(.338,.158,.041,.010,'Weather seal')
    plate(.323,.145,.039,.016,'Galvanized gunmetal')
    plate(.275,.112,.036,.021,'Satin aluminum')
    for z,y in ((-.285,-.097),(-.285,.097),(.285,-.097),(.285,.097),(0,-.125),(0,.125)):
        g.bolt(p(z,y0+y,.025),norm,.018)
    for z in (-.136,.136):
        g.cylinder(p(z,y0,.026),p(z,y0,.072),.017,'Chassis graphite',10)
    g.cylinder(p(-.136,y0,.072),p(.136,y0,.072),.017,'Chassis graphite',10)


def _reservoir(g):
    # Turned dished end caps, weld beads and rubber-lined saddle straps.
    x,y,z=.973,1.185,.51
    r=.147
    profile=[(-.69,.024),(-.676,.067),(-.646,.101),(-.602,.130),
             (-.549,.145),(-.51,r),(.51,r),(.549,.145),(.602,.130),
             (.646,.101),(.676,.067),(.69,.024)]
    def shell(zoff,radius):
        return np.array([(x+radius*math.cos(a), y+radius*math.sin(a),z+zoff)
                         for a in np.arange(24)*math.tau/24])
    for (start,r0),(end,r1) in zip(profile,profile[1:]):
        a,b=shell(start,r0),shell(end,r1)
        for i in range(len(a)):
            j=(i+1)%len(a)
            g.face([a[i],a[j],b[j],b[i]],'Galvanized gunmetal',a[i]-(x,y,z+start))
    for end in (-.69,.69):
        g.face(shell(end,.024),'Galvanized gunmetal',(0,0,end))
    for loc in (-.512,.512):
        g.cylinder((x,y,z+loc-.007),(x,y,z+loc+.007),r+.003,'Satin aluminum',24)
    for loc in (-.33,.33):
        for half,radius,mat in ((.039,r+.005,'Weather seal'),(.029,r+.011,'Zinc hardware')):
            g.cylinder((x,y,z+loc-half),(x,y,z+loc+half),radius,mat,24)
        g.beam((x-.079,1.315,z+loc),(1.136,1.509,z+loc),.084,.063,'Chassis graphite')
        g.beam((x+.075,1.316,z+loc),(1.136,1.509,z+loc),.048,.055,'Galvanized gunmetal')
        g.bolt((1.152,1.456,z+loc),(1,0,0),.022)
    # Pressure relief poppet, isolation tap, drain loop and air-supply line.
    g.cylinder((x,y,z+.689),(x,y,z+.760),.029,'Mechanism ochre',6)
    g.cylinder((x,y,z+.737),(x+.073,y,z+.737),.021,'Mechanism ochre',8)
    g.cylinder((x+.077,y-.045,z+.737),(x+.077,y+.045,z+.737),.014,'Mechanism ochre',8)
    path=[(x,y,z+.76),(x,y,z+.804),(1.00,1.207,z+.849),(1.08,1.27,z+.86),
          (1.11,1.39,z+.86),(1.108,1.452,z+.93),(1.108,1.452,2.78)]
    for a,b in zip(path,path[1:]):
        g.cylinder(a,b,.015,'Weather seal',10)
    g.cylinder((x,1.044,z+.10),(x,.993,z+.10),.020,'Mechanism ochre',8)
    g.cylinder((x-.034,.988,z+.10),(x+.034,.988,z+.10),.008,'Zinc hardware',8)
    for s in (-1,1):
        for loc in (-1.11,-.27,.81,1.64,2.39):
            g.box((s*1.109,1.486,loc),(.04,.046,.028),'Galvanized gunmetal')


def _walkway(g):
    # Serrated backing rails physically support the short grated nose platform.
    for loc in (5.35,5.49,5.63):
        g.box((0,1.837,loc),(1.645,.032,.027),'Galvanized gunmetal')
    for x in (-.78,.78):
        g.beam((x,1.708,5.28),(x,1.821,5.59),.048,.036,'Galvanized gunmetal')
        for z in (5.28,5.71):
            g.box((x+math.copysign(.027,x),1.887,z),(.096,.037,.090),'Galvanized gunmetal')
    # Bolt-on end ladder foot / open-grid half step.
    for x in (.50,1.0):
        g.beam((x,1.50,-5.076),(x,1.359,-5.337),.049,.047,'Galvanized gunmetal')
    for x in np.linspace(.49,1.01,11):
        g.box((x,1.385,-5.233),(.025,.039,.235),'Satin aluminum')
    for z in (-5.131,-5.336):
        g.box((.75,1.368,z),(.562,.040,.026),'Knuckle rail')


def add_fabrication(body,gate,rings):
    _liner_panels(body,rings)
    for s in (-1,1):
        for i,z in enumerate((-4.80,-3.47,-2.08,-.69,.76,2.07,3.43,4.93)):
            _end_gusset(body,s,z,1 if i%2==0 else -1)
        _cleanout(body,s,1.28 if s>0 else -.67)
        # Staggered stitch welds along each side of the knuckle beam. Wear panels
        # with flanged ends can be unbolted individually.
        for z in np.linspace(-4.79,4.99,17):
            _weld(body,(s*1.208,2.238,z-.088),(s*1.208,2.238,z+.04),.008)
        for z in (-4.60,-2.04,.38,2.95,4.8):
            body.box((s*1.237,2.251,z),(.045,.13,.193),'Knuckle rail')
            for dz in (-.059,.059):
                body.bolt((s*1.263,2.261,z+dz),(s,0,0),.015)
        # Retaining pins and removable clevis lock cap at the moving door joint.
        x=s*.786
        gate.cylinder((x,.142,-.54),(x+s*.013,.142,-.54),.034,'Galvanized gunmetal',12)
        gate.cylinder((x+s*.005,.160,-.570),(x+s*.005,.116,-.511),.005,'Zinc hardware',6)
    _reservoir(body)
    _walkway(body)


def add_hub(g,side):
    # Oil-bath hub service cap, recessed inspection glass and six keeper bolts.
    def cap(x,dx,r,mat,n):
        g.cylinder((side*x,0,0),(side*(x+dx),0,0),r,mat,n)
    # These components belong to the independently animated wheel, coaxial
    # with its true rotation axis. The fixed tube extends into the spindle at
    # rest, and the larger inboard drum covers suspension travel at the joint.
    cap(-.254,.168,.134,'Chassis graphite',24)
    cap(-.090,.184,.181,'Galvanized gunmetal',24)
    cap(.092,.033,.147,'Chassis graphite',24)
    cap(.212,.012,.083,'Weather seal',24)
    cap(.224,.010,.076,'Galvanized gunmetal',24)
    cap(.234,.007,.058,'Zinc hardware',12)
    cap(.241,.003,.039,'Chassis graphite',18)
    cap(.244,.002,.026,'Mechanism ochre',16)
    for t in np.arange(6)*math.tau/6:
        y,z=.064*math.cos(t),.064*math.sin(t)
        g.cylinder((side*.234,y,z),(side*.240,y,z),.009,'Zinc hardware',6)


def add_axle_mounts(g):
    """Support the first two axle stations outside the hopper's tapered sheets.

    The rear axle, bags, shocks and hangers are complete in the retained donor
    chassis. All three donor axle tubes run directly through the native hubs.
    """
    for z in (-1.493, -2.772):
        for side in (-1, 1):
            def point(x, y, dz):
                return (side*x, y, z+dz)
            # Clamp saddles and short torque arms below the air bags. The forward
            # pivot is higher than the tube while the bag seat is set aft of it.
            g.cylinder(point(.646,.51,0), point(.805,.51,0), .093,'Chassis graphite',18)
            g.box(point(.735,.613,0),(.183,.054,.20),'Galvanized gunmetal')
            g.beam(point(.665,.594,-.012), point(.680,.829,-.476),
                   .145,.086,'Chassis graphite')
            g.beam(point(.676,.59,.024), point(.751,1.125,.346),
                   .102,.088,'Chassis graphite')
            for dx in (.675,.795):
                for dz in (-.065,.066):
                    g.cylinder(point(dx,.56,dz),point(dx,.664,dz),.012,'Zinc hardware',8)
                    g.cylinder(point(dx,.637,dz),point(dx,.663,dz),.023,'Galvanized gunmetal',6)
            g.box(point(.680,.841,-.476),(.237,.044,.236),'Galvanized gunmetal')
            for y0,y1,r in ((.864,.904,.101),(.904,.981,.113),(.981,1.012,.095),
                           (1.012,1.090,.113),(1.090,1.118,.098),(1.118,1.184,.105)):
                g.cylinder(point(.680,y0,-.476),point(.680,y1,-.476),r,'Weather seal',18)
            g.cylinder(point(.680,1.183,-.476),point(.680,1.218,-.476),.119,'Galvanized gunmetal',18)
            g.box(point(.735,1.234,-.476),(.263,.051,.236),'Chassis graphite')
            # Connect both ends of the top seat directly to the solid external
            # side girder. Keep the centreline above the discharge slot open.
            for dz in (-.570,-.384):
                g.beam(point(.77,1.236,dz),point(1.142,1.483,dz),
                       .070,.066,'Chassis graphite')
            # Forward pin hanger and a shock on the inboard side of its bracket.
            g.beam(point(.759,1.123,.346),point(1.142,1.486,.317),
                   .094,.113,'Chassis graphite')
            g.cylinder(point(.701,1.126,.346),point(.813,1.126,.346),.061,'Galvanized gunmetal',14)
            g.beam(point(.740,.573,-.03),point(.778,1.201,.263),
                   .043,.042,'Galvanized gunmetal')
            g.cylinder(point(.743,.642,.003),point(.762,1.025,.181),
                       .038,'Chassis graphite',12)
    # Seal collars retain the bearings at the fixed ends of each axle tube.
    for z in (-1.493,-2.772,-4.039):
        for side in (-1,1):
            g.cylinder((side*.835,.51,z),(side*.895,.51,z),.086,'Galvanized gunmetal',18)
